//go:build linux || darwin

package main

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const (
	linuxNoReply  = 1
	darwinNoReply = 2
)

var echoRTT = regexp.MustCompile(`\btime[=<]\s*([0-9]+(?:\.[0-9]+)?)\s*ms\b`)

func platformPinger() (pingFunc, error) {
	path, err := exec.LookPath("ping")
	if err != nil {
		return nil, fmt.Errorf("the system ping command is required: %w", err)
	}
	wait := echoTimeout / time.Second
	if runtime.GOOS == "darwin" {
		wait = echoTimeout / time.Millisecond
	}
	return func(ctx context.Context, ip netip.Addr) (time.Duration, probeStatus, error) {
		return pingUnix(ctx, path, strconv.FormatInt(int64(wait), 10), ip)
	}, nil
}

func pingUnix(ctx context.Context, path, wait string, ip netip.Addr) (time.Duration, probeStatus, error) {
	ctx, cancel := context.WithTimeout(ctx, echoTimeout+pingProcessGrace)
	defer cancel()
	command := exec.CommandContext(ctx, path, "-n", "-c", "1", "-W", wait, ip.String())
	command.Env = append(os.Environ(), "LC_ALL=C")
	command.WaitDelay = pingProcessGrace
	output, err := command.CombinedOutput()
	text := string(output)
	if err == nil {
		if m := echoRTT.FindStringSubmatch(text); m != nil {
			if ms, parseErr := strconv.ParseFloat(m[1], 64); parseErr == nil && ms >= 0 {
				return time.Duration(ms * float64(time.Millisecond)), reply, nil
			}
		}
		return 0, localFailure, errors.New("could not read RTT from system ping")
	}
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return 0, timeout, nil
	}
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		return 0, localFailure, err
	}
	lower := strings.ToLower(text)
	switch {
	case strings.Contains(lower, "operation not permitted"), strings.Contains(lower, "permission denied"):
		return 0, localFailure, errors.New("the system ping command does not have ICMP permission")
	case strings.Contains(lower, "unreachable"), strings.Contains(lower, "no route to host"),
		strings.Contains(lower, "time to live exceeded"), strings.Contains(lower, "ttl expired"):
		return 0, unreachable, nil
	case runtime.GOOS == "darwin" && exitErr.ExitCode() == darwinNoReply,
		runtime.GOOS == "linux" && exitErr.ExitCode() == linuxNoReply:
		return 0, timeout, nil
	}
	return 0, localFailure, fmt.Errorf("system ping failed (%v): %q", err, strings.TrimSpace(text))
}

func launchedInOwnConsole() bool { return false }
