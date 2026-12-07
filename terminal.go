package main

import (
	"io"
	"os"
)

const (
	ansiBold    = "\x1b[1m"
	ansiMagenta = "\x1b[1;35m"
	ansiGreen   = "\x1b[32m"
	ansiYellow  = "\x1b[33m"
	ansiRed     = "\x1b[31m"
	ansiReset   = "\x1b[0m"
)

type terminalView struct {
	width int
	color bool
}

func terminalFor(w io.Writer) (terminalView, func()) {
	noop := func() {}
	f, ok := w.(*os.File)
	if !ok || os.Getenv("TERM") == "dumb" {
		return terminalView{}, noop
	}
	view := terminalView{width: terminalWidth(f)}
	if view.width == 0 || os.Getenv("NO_COLOR") != "" {
		return view, noop
	}
	var restore func()
	view.color, restore = enableTerminalColor(f)
	return view, restore
}

func (v terminalView) paint(code, text string) string {
	if v.color && text != "" {
		return code + text + ansiReset
	}
	return text
}
