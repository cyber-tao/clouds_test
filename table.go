package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/rivo/uniseg"
)

var tableHeadings = [4]string{"Cloud", "Location", "Endpoint", "RTT / status"}

const tableFrameWidth = 3*len(tableHeadings) + 1

func writeBoxTable(w io.Writer, rows []tableRow, view terminalView) bool {
	minimum := [4]int{7, 12, 12, 15}
	// Leave the last terminal cell empty to avoid an automatic line wrap.
	budget := view.width - 1 - tableFrameWidth
	if budget < sumWidths(minimum) {
		return false
	}

	widths := minimum
	for _, row := range rows {
		for col, text := range row.cells {
			widths[col] = max(widths[col], min(budget, uniseg.StringWidth(text)))
		}
	}
	for excess := sumWidths(widths) - budget; excess > 0; excess-- {
		col := 0
		for i := range widths {
			if widths[i]-minimum[i] > widths[col]-minimum[col] {
				col = i
			}
		}
		widths[col]--
	}

	writeTableRule(w, widths, "┌", "┬", "┐")
	writeBoxRow(w, tableRow{cells: tableHeadings, tone: ansiMagenta}, widths, view)
	writeTableRule(w, widths, "├", "┼", "┤")
	for _, row := range rows {
		writeBoxRow(w, row, widths, view)
	}
	writeTableRule(w, widths, "└", "┴", "┘")
	return true
}

func sumWidths(widths [4]int) int { return widths[0] + widths[1] + widths[2] + widths[3] }

func writeTableRule(w io.Writer, widths [4]int, left, middle, right string) {
	var parts [4]string
	for i, width := range widths {
		parts[i] = strings.Repeat("─", width+2)
	}
	fmt.Fprintln(w, left+strings.Join(parts[:], middle)+right)
}

func writeBoxRow(w io.Writer, row tableRow, widths [4]int, view terminalView) {
	var lines [4][]string
	height := 1
	for col, text := range row.cells {
		lines[col] = wrapCell(text, widths[col])
		height = max(height, len(lines[col]))
	}
	for line := range height {
		var rendered strings.Builder
		rendered.WriteString("│")
		for col, width := range widths {
			var text string
			if line < len(lines[col]) {
				text = lines[col][line]
			}
			padding := strings.Repeat(" ", width-uniseg.StringWidth(text))
			styled := view.paint(row.tone, text)
			if col == len(widths)-1 {
				styled = padding + styled
			} else {
				styled += padding
			}
			rendered.WriteString(" " + styled + " │")
		}
		fmt.Fprintln(w, rendered.String())
	}
}

func wrapCell(text string, width int) []string {
	var lines []string
	start, used := 0, 0
	clusters := uniseg.NewGraphemes(text)
	for clusters.Next() {
		n := clusters.Width()
		if used+n > width {
			pos, _ := clusters.Positions()
			lines = append(lines, text[start:pos])
			start, used = pos, 0
		}
		used += n
	}
	return append(lines, text[start:])
}
