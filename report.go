package main

import (
	"cmp"
	"fmt"
	"io"
	"slices"
	"text/tabwriter"
)

func writeReport(w io.Writer, results []result, o options) {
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
	fmt.Fprintln(w, "\nAll results")
	writeTable(w, results)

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
	fmt.Fprintf(w, "\n%d/%d replies\n", len(domestic)+len(overseas), len(results))
	if o.top == 0 {
		return
	}
	domesticLabel := "Mainland China"
	if o.domestic != nil {
		domesticLabel = "Domestic (custom pattern)"
	}
	writeTop(w, domesticLabel, domestic, o.top)
	writeTop(w, "Overseas", overseas, o.top)
}

func compareRTT(a, b result) int {
	return cmp.Or(cmp.Compare(a.rtt, b.rtt), cmp.Compare(a.node.location, b.node.location),
		cmp.Compare(a.node.cloud, b.node.cloud), cmp.Compare(a.node.endpoint, b.node.endpoint))
}

func writeTop(w io.Writer, label string, group []result, limit int) {
	slices.SortFunc(group, compareRTT)
	fmt.Fprintf(w, "\n%s — top %d\n", label, limit)
	if len(group) == 0 {
		fmt.Fprintln(w, "No replies.")
		return
	}
	writeTable(w, group[:min(limit, len(group))])
}

func writeTable(w io.Writer, results []result) {
	table := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(table, "Cloud\tEndpoint\tRTT / status\tLocation")
	for _, r := range results {
		status := string(r.status)
		if r.status == reply {
			status = latencyText(r.rtt)
		}
		location := r.node.location
		if r.err != nil {
			location += fmt.Sprintf(" (%v)", r.err)
		}
		fmt.Fprintf(table, "%s\t%s\t%s\t%s\n", r.node.cloud, r.node.endpoint, status, location)
	}
	_ = table.Flush()
}
