package main

import (
	"cmp"
	"fmt"
	"io"
	"slices"
	"strings"
	"text/tabwriter"
	"time"
	"unicode"
)

func writeReport(w io.Writer, results []result, o options, view terminalView) {
	slices.SortFunc(results, func(a, b result) int {
		if byCloud := cmp.Compare(a.node.cloud, b.node.cloud); byCloud != 0 {
			return byCloud
		}
		if (a.status == reply) != (b.status == reply) {
			if a.status == reply {
				return -1
			}
			return 1
		}
		return compareRTT(a, b)
	})
	fmt.Fprintln(w, "\n"+view.paint(ansiBold, "All results"))
	writeTable(w, results, view)

	var domestic, overseas []result
	for _, r := range results {
		if r.status != reply {
			continue
		}
		if o.isDomestic(r.node.location) {
			domestic = append(domestic, r)
		} else {
			overseas = append(overseas, r)
		}
	}
	fmt.Fprintln(w, "\n"+view.paint(ansiBold, fmt.Sprintf("%d/%d replies", len(domestic)+len(overseas), len(results))))
	if o.top == 0 {
		return
	}
	domesticLabel := "Mainland China"
	if o.domestic != nil {
		domesticLabel = "Domestic (custom pattern)"
	}
	writeTop(w, domesticLabel, domestic, o.top, view)
	writeTop(w, "Overseas", overseas, o.top, view)
}

func compareRTT(a, b result) int {
	return cmp.Or(cmp.Compare(a.rtt, b.rtt), cmp.Compare(a.node.location, b.node.location),
		cmp.Compare(a.node.cloud, b.node.cloud), cmp.Compare(a.node.endpoint, b.node.endpoint))
}

func writeTop(w io.Writer, label string, group []result, limit int, view terminalView) {
	slices.SortFunc(group, compareRTT)
	fmt.Fprintln(w, "\n"+view.paint(ansiBold, fmt.Sprintf("%s — top %d", label, limit)))
	if len(group) == 0 {
		fmt.Fprintln(w, "No replies.")
		return
	}
	writeTable(w, group[:min(limit, len(group))], view)
}

type tableRow struct {
	cells [4]string
	tone  string
}

func writeTable(w io.Writer, results []result, view terminalView) {
	rows := make([]tableRow, 0, len(results))
	for _, r := range results {
		status := string(r.status)
		if r.status == reply {
			status = latencyText(r.rtt)
		}
		location := r.node.location
		if r.err != nil {
			location += fmt.Sprintf(" (%v)", r.err)
		}
		row := tableRow{cells: [4]string{r.node.cloud, location, r.node.endpoint, status}, tone: resultTone(r)}
		for i, text := range row.cells {
			row.cells[i] = cleanCell(text)
		}
		rows = append(rows, row)
	}
	if view.width > 0 {
		if writeBoxTable(w, rows, view) {
			return
		}
		for _, row := range rows {
			cloud, location, endpoint, status := row.cells[0], row.cells[1], row.cells[2], row.cells[3]
			fmt.Fprintf(w, "%s  %s\n  %s · %s\n", view.paint(row.tone, status), cloud, location, endpoint)
		}
		return
	}

	table := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(table, "Cloud\tEndpoint\tRTT / status\tLocation")
	for _, row := range rows {
		fmt.Fprintf(table, "%s\t%s\t%s\t%s\n", row.cells[0], row.cells[2], row.cells[3], row.cells[1])
	}
	_ = table.Flush()
}

func resultTone(r result) string {
	switch {
	case r.status != reply, r.rtt >= 200*time.Millisecond:
		return ansiRed
	case r.rtt >= 100*time.Millisecond:
		return ansiYellow
	default:
		return ansiGreen
	}
}

func cleanCell(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Zl, r) || unicode.Is(unicode.Zp, r) {
			return ' '
		}
		return r
	}, text)
}
