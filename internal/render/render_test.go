package render

import (
	"strings"
	"testing"

	"github.com/aknabi/chatx/internal/conversation"
	"github.com/aknabi/chatx/internal/exportdata"
	"github.com/aknabi/chatx/internal/testutil"
)

func TestMarkdownRendersActiveBranch(t *testing.T) {
	all, err := exportdata.Read(testutil.FixturePath(t, "conversations.json"))
	if err != nil {
		t.Fatal(err)
	}
	item, err := conversation.RequireOne(conversation.Match(all, conversation.Filter{
		Query: "Garden Shed Planning",
		Exact: true,
	}))
	if err != nil {
		t.Fatal(err)
	}

	output := Markdown(item, false)
	if !strings.Contains(output, "# Garden Shed Planning") {
		t.Fatal("missing title")
	}
	if strings.Contains(output, "inactive draft branch") {
		t.Fatal("included inactive branch")
	}
}

func TestSafeFilename(t *testing.T) {
	got := SafeFilename(`A/B: "Test"?`, "md")
	if got != `A_B_ _Test__.md` {
		t.Fatalf("SafeFilename = %q", got)
	}
}
