package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"regexp"
	"runtime"
	"strings"
)

type options struct {
	file                  string
	clouds                stringList
	locations             []*regexp.Regexp
	domestic              *regexp.Regexp
	top, workers          int
	noUpdate, showVersion bool
}

type stringList []string

func (s *stringList) String() string { return strings.Join(*s, ", ") }

func (s *stringList) Set(value string) error {
	if strings.TrimSpace(value) == "" {
		return errors.New("value must not be empty")
	}
	*s = append(*s, value)
	return nil
}

func parseOptions(args []string, diag io.Writer) (options, error) {
	var o options
	var locations stringList
	var domestic string
	f := flag.NewFlagSet(projectName, flag.ContinueOnError)
	f.SetOutput(io.Discard)
	f.Usage = func() {
		fmt.Fprint(diag, `Usage: clouds-test [options]

Measure IPv4 ICMP round-trip times from this computer to cloud endpoints.

Options:
  -f, --file PATH                  Read only this UTF-8 server CSV.
  -c, --cloud CLOUD [CLOUD ...]     Match cloud names exactly.
  -l, --location REGEX [REGEX ...] Match locations (case insensitive).
  -t, --top N                      Rank up to N replies per group (default 5; 0 disables).
  -w, --workers N                  Set concurrent probes (1–64; default min(32, CPUs+4)).
  -d, --domestic-pattern REGEX     Override the Mainland China grouping.
      --no-update                  Skip the online server list, not the probes.
      --version                    Show program version.
  -h, --help                       Show this help.
`)
	}
	f.StringVar(&o.file, "file", "", "read this CSV")
	f.StringVar(&o.file, "f", "", "read this CSV")
	f.Var(&o.clouds, "cloud", "filter by cloud names")
	f.Var(&o.clouds, "c", "filter by cloud names")
	f.Var(&locations, "location", "filter by location patterns")
	f.Var(&locations, "l", "filter by location patterns")
	f.StringVar(&domestic, "domestic-pattern", "", "override the domestic grouping")
	f.StringVar(&domestic, "d", "", "override the domestic grouping")
	f.IntVar(&o.top, "top", defaultTop, "rank this many replies per group")
	f.IntVar(&o.top, "t", defaultTop, "rank this many replies per group")
	workers := min(defaultWorkerLimit, runtime.NumCPU()+defaultWorkerExtra)
	f.IntVar(&o.workers, "workers", workers, "set concurrent probes")
	f.IntVar(&o.workers, "w", workers, "set concurrent probes")
	f.BoolVar(&o.noUpdate, "no-update", false, "skip fetching the online server list")
	f.BoolVar(&o.showVersion, "version", false, "show program version")

	flags := expandListArgs(args)
	if err := f.Parse(flags); err != nil {
		return options{}, err
	}
	if f.NArg() != 0 {
		return options{}, fmt.Errorf("unexpected argument %q", f.Arg(0))
	}
	var hasFile, hasDomestic bool
	f.Visit(func(p *flag.Flag) {
		hasFile = hasFile || p.Name == "file" || p.Name == "f"
		hasDomestic = hasDomestic || p.Name == "domestic-pattern" || p.Name == "d"
	})
	if hasFile && o.file == "" {
		return options{}, errors.New("--file needs a non-empty path")
	}
	if hasDomestic && domestic == "" {
		return options{}, errors.New("--domestic-pattern needs a non-empty pattern")
	}
	if o.top < 0 {
		return options{}, errors.New("--top must be at least 0")
	}
	if o.workers < 1 || o.workers > maxWorkers {
		return options{}, fmt.Errorf("--workers must be between 1 and %d", maxWorkers)
	}
	for _, pattern := range locations {
		re, err := regexp.Compile("(?i)" + pattern)
		if err != nil {
			return options{}, fmt.Errorf("invalid --location pattern %q: %w", pattern, err)
		}
		o.locations = append(o.locations, re)
	}
	if hasDomestic {
		re, err := regexp.Compile("(?i)" + domestic)
		if err != nil {
			return options{}, fmt.Errorf("invalid --domestic-pattern %q: %w", domestic, err)
		}
		o.domestic = re
	}
	return o, nil
}

func expandListArgs(args []string) []string {
	var expanded []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			return append(expanded, args[i:]...)
		}
		switch strings.TrimLeft(arg, "-") {
		case "c", "cloud", "l", "location":
			if strings.HasPrefix(arg, "-") && i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
				for i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
					i++
					expanded = append(expanded, arg+"="+args[i])
				}
				continue
			}
			if strings.HasPrefix(arg, "-") {
				arg += "="
			}
		case "f", "file", "t", "top", "w", "workers", "d", "domestic-pattern":
			if strings.HasPrefix(arg, "-") && i+1 < len(args) {
				expanded = append(expanded, arg, args[i+1])
				i++
				continue
			}
		}
		expanded = append(expanded, arg)
	}
	return expanded
}

func (o options) includes(n node) bool {
	if len(o.clouds) != 0 {
		matched := false
		for _, cloud := range o.clouds {
			matched = matched || n.cloud == cloud
		}
		if !matched {
			return false
		}
	}
	for _, pattern := range o.locations {
		if pattern.MatchString(n.location) {
			return true
		}
	}
	return len(o.locations) == 0
}

func (o options) isDomestic(location string) bool {
	if o.domestic != nil {
		return o.domestic.MatchString(location)
	}
	location = strings.ToLower(location)
	return strings.Contains(location, china) && !strings.Contains(location, hongKong) && !strings.Contains(location, taipei)
}
