package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
)

var version = "dev"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()

	if len(os.Args) == 1 && launchedInOwnConsole() {
		fmt.Fprint(os.Stderr, "\nPress Enter to close... ")
		_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
	}
	os.Exit(code)
}

func run(ctx context.Context, args []string, out, diag io.Writer) int {
	o, err := parseOptions(args, diag)
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	if err != nil {
		fmt.Fprintf(diag, "%s: %v\n", projectName, err)
		return 2
	}
	if o.showVersion {
		fmt.Fprintf(out, "%s %s\n", projectName, version)
		return 0
	}

	data, err := loadDataset(ctx, o.file, o.noUpdate, diag)
	if ctx.Err() != nil {
		fmt.Fprintln(diag, "Test interrupted.")
		return 130
	}
	if err != nil {
		fmt.Fprintf(diag, "%s: %v\n", projectName, err)
		return 1
	}
	var targets []node
	for _, n := range data.nodes {
		if o.includes(n) {
			targets = append(targets, n)
		}
	}
	fmt.Fprintf(diag, "Server list: %s (%d entries)\n", data.source, len(data.nodes))
	if len(targets) == 0 {
		fmt.Fprintln(diag, "No endpoints match the filters.")
		return 1
	}

	ping, err := platformPinger()
	if err != nil {
		fmt.Fprintf(diag, "ICMP is unavailable: %v\n", err)
		return 1
	}
	diagView, restoreDiag := terminalFor(diag)
	defer restoreDiag()
	progress := startProbeProgress(diag, diagView, len(targets))
	results := make([]result, 0, len(targets))
	for r := range runProbes(ctx, ping, targets, data.publicOnly, o.workers) {
		results = append(results, r)
		progress.update(len(results))
	}
	progress.finish(len(results))
	if ctx.Err() != nil {
		fmt.Fprintln(diag, "Test interrupted.")
		return 130
	}
	outView, restoreOut := terminalFor(out)
	defer restoreOut()
	writeReport(out, results, o, outView)
	for _, r := range results {
		if r.status != localFailure {
			return 0
		}
	}
	fmt.Fprintln(diag, "ICMP could not run on this computer. See the local errors above.")
	return 1
}
