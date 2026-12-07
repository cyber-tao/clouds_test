package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"strings"
	"sync"
	"time"
)

type pingFunc func(context.Context, netip.Addr) (time.Duration, probeStatus, error)

type probeStatus string

const (
	reply         = probeStatus("Reply")
	timeout       = probeStatus("Timeout")
	unreachable   = probeStatus("Unreachable")
	resolveFailed = probeStatus("DNS failure")
	blocked       = probeStatus("Blocked address")
	localFailure  = probeStatus("Local error")
)

var nonPublicIPv4 = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("192.88.99.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"),
}

type result struct {
	node   node
	rtt    time.Duration
	status probeStatus
	err    error
}

func allowedAddress(ip netip.Addr, publicOnly bool) bool {
	if !ip.Is4() {
		return false
	}
	if !publicOnly {
		return ip.IsGlobalUnicast() || ip.IsLoopback() || ip.IsLinkLocalUnicast()
	}
	if !ip.IsGlobalUnicast() || ip.IsPrivate() {
		return false
	}
	for _, prefix := range nonPublicIPv4 {
		if prefix.Contains(ip) {
			return false
		}
	}
	return true
}

func resolveAddress(ctx context.Context, endpoint string, publicOnly bool) (netip.Addr, probeStatus, error) {
	if ip, err := netip.ParseAddr(endpoint); err == nil {
		if allowedAddress(ip, publicOnly) {
			return ip, reply, nil
		}
		return netip.Addr{}, blocked, errors.New("IP address is disallowed")
	}
	ctx, cancel := context.WithTimeout(ctx, resolveTimeout)
	defer cancel()
	if publicOnly && !strings.HasSuffix(endpoint, ".") {
		endpoint += "."
	}
	addresses, err := net.DefaultResolver.LookupNetIP(ctx, "ip4", endpoint)
	if err != nil {
		return netip.Addr{}, resolveFailed, err
	}
	if len(addresses) == 0 {
		return netip.Addr{}, resolveFailed, errors.New("no IPv4 addresses returned")
	}
	for _, ip := range addresses {
		ip = ip.Unmap()
		if allowedAddress(ip, publicOnly) {
			return ip, reply, nil
		}
	}
	return netip.Addr{}, blocked, errors.New("no permitted IPv4 address")
}

func probeNode(ctx context.Context, ping pingFunc, n node, publicOnly bool) result {
	r := result{node: n}
	ip, status, err := resolveAddress(ctx, n.endpoint, publicOnly)
	if err != nil {
		r.status, r.err = status, err
		return r
	}
	r.rtt, r.status, r.err = ping(ctx, ip)
	return r
}

func runProbes(ctx context.Context, ping pingFunc, nodes []node, publicOnly bool, workers int) <-chan result {
	jobs := make(chan node, len(nodes))
	for _, n := range nodes {
		jobs <- n
	}
	close(jobs)

	results := make(chan result)
	var group sync.WaitGroup
	for range min(workers, len(nodes)) {
		group.Go(func() {
			for n := range jobs {
				if ctx.Err() != nil {
					return
				}
				r := probeNode(ctx, ping, n, publicOnly)
				select {
				case results <- r:
				case <-ctx.Done():
					return
				}
			}
		})
	}
	go func() {
		group.Wait()
		close(results)
	}()
	return results
}

func latencyText(rtt time.Duration) string {
	return fmt.Sprintf("%.2f ms", float64(rtt)/float64(time.Millisecond))
}
