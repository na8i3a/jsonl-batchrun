package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
)

type job struct {
	ID      string          `json:"id"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

type summary struct {
	Total     int
	Succeeded int
	Failed    int
}

type result struct {
	id     string
	output string
	err    error
}

func readJobs(path string) ([]job, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open jobs: %w", err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	var jobs []job
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := bytes.TrimSpace(scanner.Bytes())
		if len(line) == 0 {
			continue
		}
		var j job
		if err := json.Unmarshal(line, &j); err != nil {
			return nil, fmt.Errorf("%s:%d: %w", path, lineNo, err)
		}
		if j.ID == "" {
			return nil, fmt.Errorf("%s:%d: missing id", path, lineNo)
		}
		jobs = append(jobs, j)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read jobs: %w", err)
	}
	return jobs, nil
}

func run(ctx context.Context, cfg config, out io.Writer) (summary, error) {
	jobs, err := readJobs(cfg.JobsPath)
	if err != nil {
		return summary{}, err
	}
	var s summary
	s.Total = len(jobs)
	if len(jobs) == 0 {
		return s, nil
	}

	sem := make(chan struct{}, cfg.Concurrency)
	results := make(chan result, len(jobs))
	var wg sync.WaitGroup
	for _, j := range jobs {
		j := j
		wg.Add(1)
		go func() {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				results <- result{id: j.ID, err: ctx.Err()}
				return
			}
			results <- executeJob(ctx, cfg.Command, j)
		}()
	}
	go func() {
		wg.Wait()
		close(results)
	}()

	for res := range results {
		if res.err != nil {
			s.Failed++
			fmt.Fprintf(out, "FAIL %s: %v\n", res.id, res.err)
			if res.output != "" {
				fmt.Fprintf(out, "%s\n", strings.TrimRight(res.output, "\n"))
			}
			continue
		}
		s.Succeeded++
		fmt.Fprintf(out, "OK %s\n", res.id)
	}
	return s, nil
}

func executeJob(ctx context.Context, command []string, j job) result {
	cmd := exec.CommandContext(ctx, command[0], command[1:]...)
	payload, err := json.Marshal(j)
	if err != nil {
		return result{id: j.ID, err: err}
	}
	cmd.Stdin = bytes.NewReader(append(payload, '\n'))
	cmd.Env = append(os.Environ(), "BATCHRUN_JOB_ID="+j.ID)
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err = cmd.Run()
	return result{id: j.ID, output: buf.String(), err: err}
}
