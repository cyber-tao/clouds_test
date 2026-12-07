package main

import (
	"bytes"
	"errors"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/rivo/uniseg"
)

func TestResultTone(t *testing.T) {
	for _, tt := range []struct {
		status probeStatus
		rtt    time.Duration
		want   string
	}{
		{reply, 100*time.Millisecond - time.Nanosecond, ansiGreen},
		{reply, 100 * time.Millisecond, ansiYellow},
		{reply, 200*time.Millisecond - time.Nanosecond, ansiYellow},
		{reply, 200 * time.Millisecond, ansiRed},
		{timeout, 0, ansiRed},
		{localFailure, 0, ansiRed},
	} {
		if got := resultTone(result{status: tt.status, rtt: tt.rtt}); got != tt.want {
			t.Errorf("resultTone(%v, %s) = %q, want %q", tt.status, tt.rtt, got, tt.want)
		}
	}
}

func TestReportBoxAlignsUnicode(t *testing.T) {
	results := []result{
		{node: node{cloud: "Example", location: "北京 (Beijing) 日本 (Tokyo)", endpoint: "long-loopback.example.test"}, status: reply, rtt: 123 * time.Millisecond},
		{node: node{cloud: "Example", location: "台北 (Taipei)", endpoint: "127.0.0.1"}, status: localFailure, err: errors.New("probe failed\n\x1b[2J")},
	}
	const width = 64
	var styled, unstyled bytes.Buffer
	writeTable(&styled, results, terminalView{width: width, color: true})
	writeTable(&unstyled, results, terminalView{width: width})
	for _, token := range []string{ansiMagenta + "Cloud", ansiYellow + "123.00 ms", ansiRed + "Local error"} {
		if !strings.Contains(styled.String(), token) {
			t.Errorf("colored table missing %q:\n%s", token, styled.String())
		}
	}
	if strings.Contains(styled.String(), "\x1b[2J") {
		t.Fatal("table contains a terminal command from a result")
	}
	if stripped := regexp.MustCompile(`\x1b\[[\d;]*m`).ReplaceAllString(styled.String(), ""); stripped != unstyled.String() {
		t.Fatal("ANSI styling changed cell alignment")
	}
	lines := strings.Split(strings.TrimSuffix(unstyled.String(), "\n"), "\n")
	if len(lines) <= 6 || !strings.HasPrefix(lines[0], "┌") {
		t.Fatalf("expected a box table with wrapped content:\n%s", unstyled.String())
	}
	for _, line := range lines {
		if got := uniseg.StringWidth(line); got != width-1 {
			t.Errorf("line has width %d, want %d: %q", got, width-1, line)
		}
	}
}

func TestReportPlainKeepsGroupsAndStatuses(t *testing.T) {
	results := []result{
		{node: node{cloud: "Example", location: "China Slow", endpoint: "127.0.0.3"}, status: reply, rtt: 200 * time.Millisecond},
		{node: node{cloud: "Example", location: "Japan", endpoint: "127.0.0.2"}, status: timeout},
		{node: node{cloud: "Example", location: "China Fast", endpoint: "127.0.0.1"}, status: reply, rtt: 20 * time.Millisecond},
	}
	var out bytes.Buffer
	writeReport(&out, results, options{top: 1}, terminalView{})
	text := out.String()
	if strings.ContainsAny(text, "\x1b\r┌│") {
		t.Fatalf("plain output contains terminal formatting: %q", text)
	}
	all, rankings, ok := strings.Cut(text, "Mainland China — top 1")
	if !ok || !strings.Contains(all, "2/3 replies") || !strings.Contains(all, "Timeout") {
		t.Fatalf("missing results or rankings:\n%s", text)
	}
	if strings.Index(all, "China Fast") > strings.Index(all, "China Slow") {
		t.Fatalf("results not sorted by RTT:\n%s", all)
	}
	if !strings.Contains(rankings, "China Fast") || strings.Contains(rankings, "China Slow") ||
		!strings.Contains(rankings, "Overseas — top 1\nNo replies.") {
		t.Fatalf("unexpected rankings:\n%s", rankings)
	}
}
