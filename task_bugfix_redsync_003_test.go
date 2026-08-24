package redsync

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixRedsync003SourceContract(t *testing.T) {
    source, err := os.ReadFile("redsync.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "quorum:        len(r.pools)/2 + 1,") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "quorum:        len(r.pools)/2 - 1,") {
        t.Fatalf("mutated source contract is still present")
    }
}
