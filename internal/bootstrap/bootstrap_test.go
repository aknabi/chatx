package bootstrap

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aknabi/chatx/internal/exportdata"
	"github.com/aknabi/chatx/internal/testutil"
)

func TestBundle(t *testing.T) {
	all, err := exportdata.Read(testutil.FixturePath(t, "conversations.json"))
	if err != nil {
		t.Fatal(err)
	}
	selected, err := Select(all, Manifest{Project: "Home Lab"})
	if err != nil {
		t.Fatal(err)
	}
	output := Bundle("Home Lab Sources", selected, false)
	if !strings.Contains(output, "# Home Lab Sources") {
		t.Fatal("missing bundle title")
	}
	if strings.Contains(output, "Weekend Meal Prep") {
		t.Fatal("included unrelated conversation")
	}
}

func TestPromptPackage(t *testing.T) {
	all, err := exportdata.Read(testutil.FixturePath(t, "conversations.json"))
	if err != nil {
		t.Fatal(err)
	}
	manifest := Manifest{
		Name:          "Focused Sources",
		Conversations: []string{"Weekend Meal Prep"},
		Mode:          "prompt",
	}
	selected, err := Select(all, manifest)
	if err != nil {
		t.Fatal(err)
	}

	outputDir := filepath.Join(t.TempDir(), "package")
	if err := WritePromptPackage(outputDir, manifest, selected); err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"INSTRUCTIONS.md", "manifest.json", "source-index.json"} {
		if _, err := os.Stat(filepath.Join(outputDir, name)); err != nil {
			t.Fatalf("missing %s: %v", name, err)
		}
	}
}

func TestProjectRestrictsExplicitConversationSelection(t *testing.T) {
	all, err := exportdata.Read(testutil.FixturePath(t, "conversations.json"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = Select(all, Manifest{
		Project:       "Home Lab",
		Conversations: []string{"Weekend Meal Prep"},
	})
	if err == nil || !strings.Contains(err.Error(), "no matching conversation") {
		t.Fatalf("expected project-restricted selection error, got %v", err)
	}
}

func TestPromptPackageRejectsIncludedFilenameCollisions(t *testing.T) {
	all, err := exportdata.Read(testutil.FixturePath(t, "conversations.json"))
	if err != nil {
		t.Fatal(err)
	}
	selected, err := Select(all, Manifest{Conversations: []string{"Weekend Meal Prep"}})
	if err != nil {
		t.Fatal(err)
	}

	firstDir := filepath.Join(t.TempDir(), "one")
	secondDir := filepath.Join(t.TempDir(), "two")
	if err := os.MkdirAll(firstDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(secondDir, 0o755); err != nil {
		t.Fatal(err)
	}
	first := filepath.Join(firstDir, "notes.md")
	second := filepath.Join(secondDir, "notes.md")
	if err := os.WriteFile(first, []byte("one"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(second, []byte("two"), 0o644); err != nil {
		t.Fatal(err)
	}

	err = WritePromptPackage(filepath.Join(t.TempDir(), "package"), Manifest{Files: []string{first, second}}, selected)
	if err == nil || !strings.Contains(err.Error(), "same destination name") {
		t.Fatalf("expected included-file collision error, got %v", err)
	}
}

func TestPromptPackageRejectsNonEmptyOutputDirectory(t *testing.T) {
	all, err := exportdata.Read(testutil.FixturePath(t, "conversations.json"))
	if err != nil {
		t.Fatal(err)
	}
	selected, err := Select(all, Manifest{Conversations: []string{"Weekend Meal Prep"}})
	if err != nil {
		t.Fatal(err)
	}

	outputDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(outputDir, "stale.md"), []byte("stale"), 0o644); err != nil {
		t.Fatal(err)
	}
	err = WritePromptPackage(outputDir, Manifest{}, selected)
	if err == nil || !strings.Contains(err.Error(), "is not empty") {
		t.Fatalf("expected non-empty output error, got %v", err)
	}
}
