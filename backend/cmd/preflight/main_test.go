package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/abhishekatirath/claudetestwebsite/backend/internal/release"
)

func TestPrintSummary(t *testing.T) {
	var b bytes.Buffer
	Print(&b, release.Report{{Status: release.Pass, Name: "a", Detail: "ok"}, {Status: release.Fail, Name: "b", Detail: "bad"}})
	out := b.String()
	if !strings.Contains(out, "1 passed, 0 warnings, 1 failed.") || !strings.Contains(out, "Not ready") {
		t.Fatalf("summary: %s", out)
	}
}
