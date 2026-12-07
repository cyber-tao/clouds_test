package main

import (
	"context"
	"encoding/binary"
	"fmt"
	"net/netip"
	"os"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	icmpSuccess              = 0
	icmpNetworkUnreachable   = 11002
	icmpHostUnreachable      = 11003
	icmpProtocolUnreachable  = 11004
	icmpPortUnreachable      = 11005
	icmpRequestTimedOut      = 11010
	icmpBadRoute             = 11012
	icmpTTLExpired           = 11013
	icmpTTLExpiredReassembly = 11014
	icmpBadDestination       = 11018
	icmpEchoDataSize         = 8
	icmpReplyBufferSize      = 64
)

var (
	ipHelper           = windows.NewLazySystemDLL("iphlpapi.dll")
	icmpCreate         = ipHelper.NewProc("IcmpCreateFile")
	icmpSend           = ipHelper.NewProc("IcmpSendEcho")
	icmpClose          = ipHelper.NewProc("IcmpCloseHandle")
	consoleProcessList = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetConsoleProcessList")
)

type echoReply struct {
	address, status, roundTripTime uint32
	_                              [icmpReplyBufferSize - 3*4]byte
}

func platformPinger() (pingFunc, error) {
	for _, proc := range []*windows.LazyProc{icmpCreate, icmpSend, icmpClose} {
		if err := proc.Find(); err != nil {
			return nil, err
		}
	}
	return pingWindows, nil
}

func pingWindows(ctx context.Context, ip netip.Addr) (time.Duration, probeStatus, error) {
	if err := ctx.Err(); err != nil {
		return 0, localFailure, err
	}
	handle, _, err := icmpCreate.Call()
	if windows.Handle(handle) == windows.InvalidHandle {
		return 0, localFailure, fmt.Errorf("IcmpCreateFile: %w", err)
	}
	defer icmpClose.Call(handle)

	wait := echoTimeout
	if deadline, ok := ctx.Deadline(); ok {
		wait = min(wait, time.Until(deadline))
	}
	if wait <= 0 {
		return 0, timeout, nil
	}
	addr := ip.As4()
	var request [icmpEchoDataSize]byte
	var response echoReply
	n, _, callErr := icmpSend.Call(handle, uintptr(binary.LittleEndian.Uint32(addr[:])),
		uintptr(unsafe.Pointer(&request[0])), uintptr(len(request)), 0,
		uintptr(unsafe.Pointer(&response)), unsafe.Sizeof(response),
		uintptr(max(1, wait.Milliseconds())))
	if n != 0 && response.status == icmpSuccess {
		return time.Duration(response.roundTripTime) * time.Millisecond, reply, nil
	}
	code := response.status
	if n == 0 {
		if errno, ok := callErr.(syscall.Errno); ok {
			code = uint32(errno)
		}
	}
	switch code {
	case icmpRequestTimedOut:
		return 0, timeout, nil
	case icmpNetworkUnreachable, icmpHostUnreachable, icmpProtocolUnreachable, icmpPortUnreachable,
		icmpBadRoute, icmpTTLExpired, icmpTTLExpiredReassembly, icmpBadDestination:
		return 0, unreachable, fmt.Errorf("ICMP status %d", code)
	}
	if n == 0 {
		return 0, localFailure, fmt.Errorf("IcmpSendEcho: %w", callErr)
	}
	return 0, unreachable, fmt.Errorf("ICMP status %d", code)
}

func launchedInOwnConsole() bool {
	for _, file := range []*os.File{os.Stdin, os.Stdout, os.Stderr} {
		var mode uint32
		if windows.GetConsoleMode(windows.Handle(file.Fd()), &mode) != nil {
			return false
		}
	}
	if consoleProcessList.Find() != nil {
		return false
	}
	var pid uint32
	n, _, _ := consoleProcessList.Call(uintptr(unsafe.Pointer(&pid)), 1)
	return n == 1 && pid == uint32(os.Getpid())
}
