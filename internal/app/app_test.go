package app

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aknabi/chatx/internal/testutil"
)

func TestEveryCommandSupportsHelp(t *testing.T) {
	commands := []string{
		"list", "find", "search", "grep", "stats",
		"projects", "timeline", "export", "export-all", "bootstrap",
	}
	for _, command := range commands {
		t.Run(command, func(t *testing.T) {
			var stdout bytes.Buffer
			if err := Run([]string{command, "--help"}, "test", &stdout, &bytes.Buffer{}); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(stdout.String(), "Usage:") {
				t.Fatalf("help output missing usage: %q", stdout.String())
			}
		})
	}
}

func TestExportCommand(t *testing.T) {
	var stdout bytes.Buffer
	output := filepath.Join(t.TempDir(), "conversation.md")
	err := Run([]string{
		"export",
		"--input", testutil.FixturePath(t, "conversations.json"),
		"--query", "Weekend Meal Prep",
		"--exact",
		"--output", output,
	}, "test", &stdout, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stdout.String(), output) {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

func TestAmbiguousExportFails(t *testing.T) {
	err := Run([]string{
		"export",
		"--input", testutil.FixturePath(t, "conversations.json"),
		"--query", "Garden",
	}, "test", &bytes.Buffer{}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "refusing to guess") {
		t.Fatalf("expected ambiguity error, got %v", err)
	}
}

func TestListRejectsUnsupportedFormat(t *testing.T) {
	err := Run([]string{
		"list",
		"--input", testutil.FixturePath(t, "conversations.json"),
		"--format", "xml",
	}, "test", &bytes.Buffer{}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "unsupported format") {
		t.Fatalf("expected unsupported format error, got %v", err)
	}
}

func TestSearchRejectsUnsupportedFormat(t *testing.T) {
	err := Run([]string{
		"search",
		"--input", testutil.FixturePath(t, "conversations.json"),
		"--query", "standing water",
		"--format", "yaml",
	}, "test", &bytes.Buffer{}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "unsupported format") {
		t.Fatalf("expected unsupported format error, got %v", err)
	}
}

func TestExportAllRejectsFilenameCollisions(t *testing.T) {
	fixture := testutil.TempFile(t, "duplicates.json", `[
		{"title":"Same Title","conversation_id":"one","mapping":{}},
		{"title":"Same Title","conversation_id":"two","mapping":{}}
	]`)
	err := Run([]string{
		"export-all",
		"--input", fixture,
		"--output", t.TempDir(),
	}, "test", &bytes.Buffer{}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "filename collision") {
		t.Fatalf("expected filename collision error, got %v", err)
	}
}

func TestExportTreatsTrailingSeparatorAsDirectory(t *testing.T) {
	outputDir := filepath.Join(t.TempDir(), "nested") + string(os.PathSeparator)
	err := Run([]string{
		"export",
		"--input", testutil.FixturePath(t, "conversations.json"),
		"--query", "Weekend Meal Prep",
		"--exact",
		"--output", outputDir,
	}, "test", &bytes.Buffer{}, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(outputDir, "Weekend Meal Prep.md")); err != nil {
		t.Fatalf("expected exported file: %v", err)
	}
}

func TestCommandsRejectUnsupportedFormats(t *testing.T) {
	fixture := testutil.FixturePath(t, "conversations.json")
	tests := []struct {
		name string
		args []string
	}{
		{"list", []string{"list", "--input", fixture, "--format", "xml"}},
		{"find", []string{"find", "--input", fixture, "--query", "Garden", "--format", "xml"}},
		{"search", []string{"search", "--input", fixture, "--query", "garden", "--format", "xml"}},
		{"grep", []string{"grep", "--input", fixture, "--query", "garden", "--format", "xml"}},
		{"stats", []string{"stats", "--input", fixture, "--format", "xml"}},
		{"projects", []string{"projects", "--input", fixture, "--format", "xml"}},
		{"timeline", []string{"timeline", "--input", fixture, "--format", "xml"}},
		{"export", []string{"export", "--input", fixture, "--query", "Weekend Meal Prep", "--exact", "--format", "xml"}},
		{"export-all", []string{"export-all", "--input", fixture, "--output", t.TempDir(), "--format", "xml"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := Run(test.args, "test", &bytes.Buffer{}, &bytes.Buffer{})
			if err == nil || !strings.Contains(err.Error(), "unsupported format") {
				t.Fatalf("expected unsupported format error, got %v", err)
			}
		})
	}
}

func TestBootstrapRejectsUnsupportedMode(t *testing.T) {
	manifest := testutil.TempFile(t, "manifest.json", `{"name":"x","conversations":["Weekend Meal Prep"],"mode":"unknown"}`)
	err := Run([]string{
		"bootstrap",
		"--input", testutil.FixturePath(t, "conversations.json"),
		"--manifest", manifest,
		"--output", t.TempDir(),
	}, "test", &bytes.Buffer{}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "unsupported bootstrap mode") {
		t.Fatalf("expected unsupported mode error, got %v", err)
	}
}
