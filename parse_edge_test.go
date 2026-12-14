package main

import "testing"

func TestParseArgsRejectsZeroConcurrency(t *testing.T) {
	if _, err := parseArgs([]string{"jobs.jsonl", "--concurrency", "0", "--", "true"}); err == nil {
		t.Fatal("expected error for zero concurrency")
	}
}

func TestParseArgsRejectsUnknownOption(t *testing.T) {
	if _, err := parseArgs([]string{"jobs.jsonl", "--verbose", "--", "true"}); err == nil {
		t.Fatal("expected error for unknown option")
	}
}
