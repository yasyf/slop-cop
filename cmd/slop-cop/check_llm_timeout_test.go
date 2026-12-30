package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// pathWithCodexScript returns a PATH holding exactly one entry: a directory
// containing an executable named codex running script.
func pathWithCodexScript(t *testing.T, script string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "codex"), []byte(script), 0o755); err != nil { //nolint:gosec // G306: an executable stub on a test-owned temp PATH.
		t.Fatalf("write fake codex: %v", err)
	}
	return dir
}

// pathWithRetryableCodex returns a PATH holding exactly one entry: a directory
// containing a codex that fails fast with an error spawnllm classifies as
// transient, so the call spends its budget on the retry loop rather than on a
// single attempt.
func pathWithRetryableCodex(t *testing.T) string {
	t.Helper()
	return pathWithCodexScript(t, "#!/bin/sh\nsleep 0.2\necho 'rate limit exceeded' >&2\nexit 1\n")
}

// TestAutoPassTimeoutKeepsClientResults pins what a wedged provider CLI costs:
// the LLM tier, and nothing else. The auto-enabled sentence pass exhausts its
// budget, reports that under llm.sentence.error, and the client-side rules
// still return their violations under exit code 0.
func TestAutoPassTimeoutKeepsClientResults(t *testing.T) {
	t.Setenv("PATH", pathWithRetryableCodex(t))

	out, err := runCheck(t, filepath.Join("testdata", "readme.md"), "--lang=markdown", "--sentence-timeout=3s")
	if err != nil {
		t.Fatalf("an auto-enabled pass must fail open, got %v", err)
	}
	rep := decodeReport(t, out)

	if len(rep.Violations) == 0 {
		t.Fatal("client-side violations were lost with the LLM pass")
	}
	if rep.LLM == nil || rep.LLM.Sentence == nil {
		t.Fatalf("no sentence status in %+v", rep.LLM)
	}
	got := rep.LLM.Sentence
	if got.Ran || !got.Auto {
		t.Fatalf("sentence status = %+v, want an auto pass that did not run", got)
	}
	if !strings.Contains(got.Error, "timed out after 3s including retries") {
		t.Fatalf("llm.sentence.error = %q, does not report the exhausted budget", got.Error)
	}
}

// TestAutoPassProviderRejectionFailsClosed pins the failure path where the
// provider rejects a setting: an auto-enabled sentence pass must exit nonzero
// with an actionable diagnostic rather than silently succeeding.
func TestAutoPassProviderRejectionFailsClosed(t *testing.T) {
	clearEffortEnv(t)
	t.Setenv("PATH", pathWithCodexScript(t, "#!/bin/sh\necho 'invalid setting: unsupported model' >&2\nexit 1\n"))

	out, err := runCheck(t, filepath.Join("testdata", "mixed.md"), "--lang=markdown")
	if got := exitCodeFor(err); got != exitLLM {
		t.Fatalf("exit %d, want %d (err=%v)", got, exitLLM, err)
	}
	if out != "" {
		t.Fatalf("failed run wrote a report: %s", out)
	}
	if !strings.Contains(err.Error(), "--no-llm") || !strings.Contains(err.Error(), "invalid setting: unsupported model") {
		t.Fatalf("error = %q, want actionable opt-out hint and provider diagnostic", err)
	}
	if strings.Contains(err.Error(), "shipping faster than ever") {
		t.Fatalf("error leaked input text: %q", err)
	}
}
