package exportdata

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/aknabi/chatx/internal/testutil"
)

func TestReadJSONFixture(t *testing.T) {
	conversations, err := Read(testutil.FixturePath(t, "conversations.json"))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(conversations), 3; got != want {
		t.Fatalf("conversation count = %d, want %d", got, want)
	}
	if conversations[0].Title != "Garden Shed Planning" {
		t.Fatalf("first title = %q", conversations[0].Title)
	}
}

func TestReadZIP(t *testing.T) {
	fixture := testutil.FixturePath(t, "conversations.json")
	zipPath := filepath.Join(t.TempDir(), "export.zip")

	out, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	writer := zip.NewWriter(out)
	entry, err := writer.Create("conversations.json")
	if err != nil {
		t.Fatal(err)
	}
	in, err := os.Open(fixture)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(entry, in); err != nil {
		t.Fatal(err)
	}
	in.Close()
	writer.Close()
	out.Close()

	conversations, err := Read(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(conversations) != 3 {
		t.Fatalf("conversation count = %d", len(conversations))
	}
}

func TestReadDirectoryLoadsSplitConversationFiles(t *testing.T) {
	dir := t.TempDir()
	first := `[{"title":"First","conversation_id":"first","mapping":{}}]`
	second := `[{"title":"Second","conversation_id":"second","mapping":{}}]`
	if err := os.WriteFile(filepath.Join(dir, "conversations-1.json"), []byte(first), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "conversations-2.json"), []byte(second), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "unrelated.json"), []byte(`not json`), 0o644); err != nil {
		t.Fatal(err)
	}

	conversations, err := Read(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(conversations) != 2 {
		t.Fatalf("conversation count = %d, want 2", len(conversations))
	}
}

func TestReadSelectedMalformedConversationFileFails(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "conversations.json"), []byte(`not json`), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := Read(dir)
	if err == nil {
		t.Fatal("expected malformed conversation file error")
	}
}
