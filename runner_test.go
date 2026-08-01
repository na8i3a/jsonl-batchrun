package main

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseArgs(t *testing.T) {
	cfg, err := parseArgs([]string{"jobs.jsonl", "--concurrency", "3", "--", "sh", "-c", "cat"})
	if err != nil {
		t.Fatalf("parseArgs returned error: %v", err)
	}
	if cfg.JobsPath != "jobs.jsonl" {
		t.Fatalf("jobs path = %q", cfg.JobsPath)
	}
	if cfg.Concurrency != 3 {
		t.Fatalf("concurrency = %d", cfg.Concurrency)
	}
	if got := strings.Join(cfg.Command, " "); got != "sh -c cat" {
		t.Fatalf("command = %q", got)
	}
}

func TestParseArgsDefaultsAndEqualsForm(t *testing.T) {
	cfg, err := parseArgs([]string{"jobs.jsonl", "--concurrency=2", "--", "true"})
	if err != nil {
		t.Fatalf("parseArgs returned error: %v", err)
	}
	if cfg.Concurrency != 2 {
		t.Fatalf("concurrency = %d", cfg.Concurrency)
	}
}

func TestParseArgsRejectsMissingCommand(t *testing.T) {
	if _, err := parseArgs([]string{"jobs.jsonl", "--concurrency", "2"}); err == nil {
		t.Fatal("expected error for missing command")
	}
}

func TestReadJobs(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "jobs.jsonl")
	data := "\n{\"id\":\"a\",\"payload\":{\"n\":1}}\n\n{\"id\":\"b\"}\n"
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	jobs, err := readJobs(path)
	if err != nil {
		t.Fatalf("readJobs returned error: %v", err)
	}
	if len(jobs) != 2 {
		t.Fatalf("len(jobs) = %d", len(jobs))
	}
	if jobs[0].ID != "a" || jobs[1].ID != "b" {
		t.Fatalf("unexpected ids: %q %q", jobs[0].ID, jobs[1].ID)
	}
}

func TestReadJobsRejectsMissingID(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "jobs.jsonl")
	if err := os.WriteFile(path, []byte("{\"payload\":{}}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := readJobs(path); err == nil {
		t.Fatal("expected error for missing id")
	}
}

func TestRunCountsResults(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "jobs.jsonl")
	data := "{\"id\":\"a\"}\n{\"id\":\"b\"}\n{\"id\":\"c\"}\n"
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("GO_WANT_HELPER_PROCESS", "1")
	var out strings.Builder
	s, err := run(context.Background(), config{JobsPath: path, Concurrency: 2, Command: []string{exe, "-test.run=TestHelperProcess"}}, &out)
	if err != nil {
		t.Fatalf("run returned error: %v", err)
	}
	if s.Total != 3 || s.Succeeded != 3 || s.Failed != 0 {
		t.Fatalf("summary = %+v", s)
	}
	if !strings.Contains(out.String(), "OK a") {
		t.Fatalf("output missing OK a: %q", out.String())
	}
}

func TestHelperProcess(t *testing.T) {
	if os.Getenv("GO_WANT_HELPER_PROCESS") != "1" {
		return
	}
	_, _ = io.Copy(io.Discard, os.Stdin)
	os.Exit(0)
}
