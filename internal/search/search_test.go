package search

import (
	"testing"
	"unicode/utf8"

	"github.com/aknabi/chatx/internal/exportdata"
	"github.com/aknabi/chatx/internal/testutil"
)

func TestLiteralSearch(t *testing.T) {
	all, err := exportdata.Read(testutil.FixturePath(t, "conversations.json"))
	if err != nil {
		t.Fatal(err)
	}
	hits, err := Messages(all, Options{Query: "standing water"})
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 || hits[0].ConversationTitle != "Garden Shed Planning" {
		t.Fatalf("unexpected hits: %#v", hits)
	}
}

func TestRegexSearch(t *testing.T) {
	all, err := exportdata.Read(testutil.FixturePath(t, "conversations.json"))
	if err != nil {
		t.Fatal(err)
	}
	hits, err := Messages(all, Options{Query: `rakes? and shovels?`, Regex: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 {
		t.Fatalf("hit count = %d", len(hits))
	}
}

func TestUnicodeSearchProducesValidSnippet(t *testing.T) {
	all, err := exportdata.Read(testutil.FixturePath(t, "conversations.json"))
	if err != nil {
		t.Fatal(err)
	}
	all[0].Mapping["a2"].(map[string]any)["message"].(map[string]any)["content"] = map[string]any{
		"parts": []any{"Store café tools beside the façade, not near standing water."},
	}

	hits, err := Messages(all, Options{Query: "FAÇADE"})
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 {
		t.Fatalf("hit count = %d", len(hits))
	}
	if !utf8.ValidString(hits[0].Snippet) {
		t.Fatalf("snippet is not valid UTF-8: %q", hits[0].Snippet)
	}
}
