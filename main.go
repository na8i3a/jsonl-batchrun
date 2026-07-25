package main

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const usage = `usage: batchrun JOBS.jsonl [--concurrency N] -- COMMAND [ARG...]`

type config struct {
	JobsPath    string
	Concurrency int
	Command     []string
}

func parseArgs(args []string) (config, error) {
	var cfg config
	if len(args) == 0 {
		return cfg, fmt.Errorf("missing jobs file")
	}
	cfg.JobsPath = args[0]
	if cfg.JobsPath == "" {
		return cfg, fmt.Errorf("jobs file must not be empty")
	}
	cfg.Concurrency = 1
	i := 1
	for i < len(args) {
		arg := args[i]
		if arg == "--" {
			i++
			break
		}
		if arg == "--concurrency" {
			i++
			if i >= len(args) {
				return cfg, fmt.Errorf("--concurrency needs a value")
			}
			n, err := strconv.Atoi(args[i])
			if err != nil || n < 1 {
				return cfg, fmt.Errorf("concurrency must be a positive integer")
			}
			cfg.Concurrency = n
			i++
			continue
		}
		if strings.HasPrefix(arg, "--concurrency=") {
			n, err := strconv.Atoi(strings.TrimPrefix(arg, "--concurrency="))
			if err != nil || n < 1 {
				return cfg, fmt.Errorf("concurrency must be a positive integer")
			}
			cfg.Concurrency = n
			i++
			continue
		}
		return cfg, fmt.Errorf("unknown option %q before --", arg)
	}
	if i >= len(args) {
		return cfg, fmt.Errorf("missing command after --")
	}
	cfg.Command = append([]string(nil), args[i:]...)
	if len(cfg.Command) == 0 || cfg.Command[0] == "" {
		return cfg, fmt.Errorf("command must not be empty")
	}
	return cfg, nil
}

func main() {
	cfg, err := parseArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	summary, err := run(context.Background(), cfg, os.Stdout)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "processed=%d succeeded=%d failed=%d\n", summary.Total, summary.Succeeded, summary.Failed)
	if summary.Failed > 0 {
		os.Exit(1)
	}
}
