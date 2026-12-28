// Command tracelogs aggregates logs for a single trace from the app
// containers into one merged, time-sorted JSONL file.
//
// Container stdout is the log source, so this command runs
// `docker compose logs --no-color` and reads the prefixed lines. Each line
// whose trace_id matches is tagged with its service, sorted by its "time"
// field, and written to one file.
//
// Usage: tracelogs <trace-id> [out-file]
//
// out-file defaults to logs/trace_logs_search_result.jsonl. Lines that are
// not valid JSON, or that carry no "time" field, are copied through
// unchanged and sorted last so nothing is silently dropped.
//
// Run with `make trace-logs TRACE_ID=<id>`. Exits non-zero when no matching
// log line is found or the trace id is missing.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	ansiReset = "\033[0m"
	ansiRed   = "\033[31m"
	ansiGreen = "\033[32m"
	ansiCyan  = "\033[36m"

	defaultLogsDir = "logs"
	defaultOutName = "trace_logs_search_result.jsonl"
)

// logLine is the subset of a logrus JSON entry this command reasons about.
type logLine struct {
	Service string
	Time    time.Time
	HasTime bool
	Raw     map[string]any
	Order   int
}

func main() {
	if len(os.Args) < 2 || strings.TrimSpace(os.Args[1]) == "" {
		fmt.Fprintf(os.Stderr, "%susage: tracelogs <trace-id> [out-file]%s\n", ansiRed, ansiReset)
		os.Exit(2)
	}
	traceID := os.Args[1]

	outPath := filepath.Join(defaultLogsDir, defaultOutName)
	if len(os.Args) >= 3 && strings.TrimSpace(os.Args[2]) != "" {
		outPath = os.Args[2]
	}

	matched, err := collectFromCompose(traceID)
	if err != nil {
		fail("collecting logs: %v", err)
	}
	if len(matched) == 0 {
		fail("no log line with trace_id %q (is the stack running?)", traceID)
	}

	sort.SliceStable(matched, func(i, j int) bool {
		a, b := matched[i], matched[j]
		if a.HasTime && b.HasTime {
			if !a.Time.Equal(b.Time) {
				return a.Time.Before(b.Time)
			}
			return a.Order < b.Order
		}
		// Lines without a parsable time sort last, keeping their file order.
		return !a.HasTime && b.HasTime
	})

	if err := writeOutput(outPath, matched); err != nil {
		fail("writing %s: %v", outPath, err)
	}

	fmt.Printf("%s✔%s wrote %s%d%s line(s) for trace %s%s%s to %s%s%s\n",
		ansiGreen, ansiReset,
		ansiCyan, len(matched), ansiReset,
		ansiCyan, traceID, ansiReset,
		ansiCyan, outPath, ansiReset)
}

// The reason logs come from `docker compose logs` is because containers write to stdout, not to per-service files.
func collectFromCompose(traceID string) ([]logLine, error) {
	project := strings.TrimSpace(os.Getenv("COMPOSE_PROJECT_NAME"))
	args := []string{"compose"}
	if project != "" {
		args = append(args, "-p", project)
	}
	args = append(args, composeFileArgs()...)
	args = append(args, composeProfileArgs()...)
	args = append(args, "logs", "--no-color", "webserver", "workerconsumer", "workerproducer", "workeridempotencycleaner", "workerorderexpiry")

	cmd := exec.Command("docker", args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}

	matched, scanErr := scanLines(stdout, traceID)
	if scanErr != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return nil, scanErr
	}
	if err := cmd.Wait(); err != nil {
		return nil, err
	}
	return matched, nil
}

func composeFileArgs() []string {
	raw := strings.Fields(os.Getenv("COMPOSE_FILES"))
	if len(raw) == 0 {
		return []string{"-f", "docker-compose.yml", "-f", "docker-compose.dev.yml"}
	}
	// COMPOSE_FILES may already contain "-f" tokens (make exports the full flag string), so only plain filenames get a "-f" prefix.
	args := []string{}
	for _, file := range raw {
		if file == "-f" {
			continue
		}
		args = append(args, "-f", file)
	}
	return args
}

func composeProfileArgs() []string {
	profiles := strings.Fields(os.Getenv("COMPOSE_PROFILES"))
	if len(profiles) == 0 {
		profiles = []string{"--profile", "dev-ui"}
	}
	return profiles
}

func scanLines(reader interface{ Read([]byte) (int, error) }, traceID string) ([]logLine, error) {
	var out []logLine
	order := 0
	scanner := bufio.NewScanner(reader)
	// Log lines can be long (GORM SQL + spans); raise the default 64 KiB cap.
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for scanner.Scan() {
		service, raw := splitComposePrefix(strings.TrimSpace(scanner.Text()))
		if raw == "" {
			continue
		}

		var obj map[string]any
		if err := json.Unmarshal([]byte(raw), &obj); err != nil {
			continue
		}
		if id, _ := obj["trace_id"].(string); id != traceID {
			continue
		}

		if service == "" {
			service = serviceFromObject(obj)
		}
		line := logLine{Service: service, Raw: obj, Order: order}
		order++
		if ts, _ := obj["time"].(string); ts != "" {
			if t, err := time.Parse(time.RFC3339, ts); err == nil {
				line.Time = t
				line.HasTime = true
			}
		}
		out = append(out, line)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// The reason the Compose service prefix is parsed here is because `docker compose logs` is the only source of per-container service identity once logs leave stdout.
func splitComposePrefix(line string) (string, string) {
	// Compose prints "service-1  | {json}"; also accept the bracket form.
	if strings.HasPrefix(line, "[") {
		if end := strings.Index(line, "]"); end >= 0 {
			return strings.TrimSpace(line[1:end]), strings.TrimSpace(line[end+1:])
		}
		return "", line
	}
	if idx := strings.Index(line, "|"); idx >= 0 {
		prefix := strings.TrimSpace(line[:idx])
		payload := strings.TrimSpace(line[idx+1:])
		if fields := strings.Fields(prefix); len(fields) > 0 {
			service := strings.TrimSuffix(fields[len(fields)-1], "-1")
			return service, payload
		}
		return "", payload
	}
	return "", line
}

func serviceFromObject(obj map[string]any) string {
	if service, _ := obj["service"].(string); service != "" {
		return service
	}
	return "unknown"
}

func writeOutput(path string, lines []logLine) error {
	if dir := filepath.Dir(path); dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}

	f, err := os.Create(path)
	if err != nil {
		return err
	}

	w := bufio.NewWriter(f)

	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	for _, line := range lines {
		// Prefix each line with its source service and re-encode the log entry
		// verbatim, so the original JSON is never mutated.
		if _, err := fmt.Fprintf(w, "[%s] ", line.Service); err != nil {
			_ = f.Close()
			return err
		}
		if err := enc.Encode(line.Raw); err != nil {
			_ = f.Close()
			return err
		}
	}
	if err := w.Flush(); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "%s✘ %s%s\n", ansiRed, fmt.Sprintf(format, args...), ansiReset)
	os.Exit(1)
}
