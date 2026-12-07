package main

import (
	"fmt"
	"io"
	"strings"
	"time"
)

const (
	progressBarWidth = 18
	progressRefresh  = 80 * time.Millisecond
)

type probeProgress struct {
	w           io.Writer
	view        terminalView
	total       int
	digits      int
	interactive bool
	lastUpdate  time.Time
}

func startProbeProgress(w io.Writer, view terminalView, total int) probeProgress {
	p := probeProgress{w: w, view: view, total: total, digits: len(fmt.Sprint(total))}
	p.interactive = view.width > len(p.line(0))
	if p.interactive {
		fmt.Fprint(w, p.line(0))
		p.lastUpdate = time.Now()
	} else {
		fmt.Fprintf(w, "Testing %d endpoints...\n", total)
	}
	return p
}

func (p *probeProgress) line(done int) string {
	filled := done * progressBarWidth / p.total
	percentage := done * 100 / p.total
	return fmt.Sprintf("Testing %*d/%d [%s%s] %3d%%", p.digits, done, p.total,
		strings.Repeat("=", filled), strings.Repeat("-", progressBarWidth-filled), percentage)
}

func (p *probeProgress) update(done int) {
	if p.interactive {
		if done != p.total && time.Since(p.lastUpdate) < progressRefresh {
			return
		}
		line := p.line(done)
		if done == p.total {
			line = p.view.paint(ansiGreen, line)
		}
		fmt.Fprint(p.w, "\r", line)
		p.lastUpdate = time.Now()
	} else if done%progressInterval == 0 || done == p.total {
		fmt.Fprintf(p.w, "Completed %d/%d probes\n", done, p.total)
	}
}

func (p *probeProgress) finish(done int) {
	if p.interactive {
		if done != p.total {
			fmt.Fprint(p.w, "\r", p.line(done))
		}
		fmt.Fprintln(p.w)
	}
}
