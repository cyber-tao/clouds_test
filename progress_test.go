package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestProgressPlain(t *testing.T) {
	var out bytes.Buffer
	p := startProbeProgress(&out, terminalView{}, 12)
	for completed := 1; completed <= 12; completed++ {
		p.update(completed)
	}
	p.finish(12)
	want := "Testing 12 endpoints...\nCompleted 10/12 probes\nCompleted 12/12 probes\n"
	if out.String() != want {
		t.Fatalf("plain progress = %q, want %q", out.String(), want)
	}
}

func TestProgressInteractive(t *testing.T) {
	for _, tt := range []struct {
		name string
		done int
		want string
	}{
		{"complete", 15, "Testing 15/15 [==================] 100%"},
		{"interrupted", 5, "Testing  5/15 [======------------]  33%"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			p := startProbeProgress(&out, terminalView{width: 80}, 15)
			p.update(tt.done)
			p.finish(tt.done)
			if !strings.HasPrefix(out.String(), "Testing  0/15 ") || !strings.HasSuffix(out.String(), "\r"+tt.want+"\n") ||
				strings.Count(out.String(), "\n") != 1 {
				t.Fatalf("progress was not refreshed on one line: %q", out.String())
			}
		})
	}
}
