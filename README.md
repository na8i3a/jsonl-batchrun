# jsonl-batchrun

`jsonl-batchrun` runs one command per JSONL record with a bounded worker pool. It is aimed at prompt-bundle batches: each line is a self-contained job, and the child process receives that line on standard input.

## Motivation
Batch scripts often wrap a simple command in ad-hoc shell loops. Those loops either run serially or launch every job at once. This tool keeps the command contract small while making concurrency explicit and observable.

## Behavior
- Reads the jobs file line by line and ignores blank lines.
- Requires every record to be a JSON object with a non-empty `id` string.
- Starts at most `--concurrency` child processes at any time.
- Writes the original job object to child stdin as a single JSON line.
- Sets `BATCHRUN_JOB_ID` in the child environment.
- Prints `OK <id>` or `FAIL <id>: <error>` for each finished job.
- Continues after individual failures and exits non-zero if any job fails.
- Returns a usage error before reading the batch when flags are malformed.

## Usage
```
go install github.com/na8i3a/jsonl-batchrun@latest
batchrun jobs.jsonl --concurrency 4 -- ./job.sh
```
Example input:
```
{"id":"bundle-01","payload":{"prompt":"summarize"}}
{"id":"bundle-02","payload":{"prompt":"classify"}}
```
The command after `--` is executed once per record. It can read stdin or use the job id from the environment.

## Edge Cases
- A malformed JSON line stops the run before any command starts.
- Duplicate ids are allowed; the runner does not maintain a global id index.
- A missing command after `--` is treated as a usage error.
- Child stdout and stderr are combined and shown only when that job fails.

## Tests
```
go test ./...
```

## Caveats
The runner does not retry jobs, stream child output live, or persist results. Large payloads are bounded by the scanner buffer rather than by a separate queue.
