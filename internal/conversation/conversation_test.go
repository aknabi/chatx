package conversation

import (
	"strings"
	"testing"

	"github.com/aknabi/chatx/internal/exportdata"
	"github.com/aknabi/chatx/internal/testutil"
)

func TestMatchIsCaseInsensitiveSubstringByDefault(t *testing.T) {
	all, err := exportdata.Read(testutil.FixturePath(t, "conversations.json"))
	if err != nil {
		t.Fatal(err)
	}
	matches := Match(all, Filter{Query: "garden shed"})
	if len(matches) != 1 || matches[0].Title != "Garden Shed Planning" {
		t.Fatalf("unexpected matches: %#v", matches)
	}
}

func TestRequireOneRejectsAmbiguousMatches(t *testing.T) {
	all, err := exportdata.Read(testutil.FixturePath(t, "conversations.json"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = RequireOne(Match(all, Filter{Query: "garden"}))
	if err == nil || !strings.Contains(err.Error(), "refusing to guess") {
		t.Fatalf("expected ambiguity error, got %v", err)
	}
}

func TestActiveMessagesUsesCurrentBranch(t *testing.T) {
	all, err := exportdata.Read(testutil.FixturePath(t, "conversations.json"))
	if err != nil {
		t.Fatal(err)
	}
	item, err := RequireOne(Match(all, Filter{Query: "Garden Shed Planning", Exact: true}))
	if err != nil {
		t.Fatal(err)
	}

	messages := ActiveMessages(item, false)
	var joined strings.Builder
	for _, message := range messages {
		joined.WriteString(message.Text)
	}
	text := joined.String()
	if strings.Contains(text, "inactive draft branch") {
		t.Fatal("inactive branch was included")
	}
	if !strings.Contains(text, "pressure-treated framing") {
		t.Fatal("active branch answer was not included")
	}
	if strings.Contains(text, "System context") {
		t.Fatal("system message included without includeSystem")
	}
}

func TestProjectFiltering(t *testing.T) {
	all, err := exportdata.Read(testutil.FixturePath(t, "conversations.json"))
	if err != nil {
		t.Fatal(err)
	}
	matches := Match(all, Filter{Project: "Personal Planning"})
	if len(matches) != 1 || matches[0].Title != "Weekend Meal Prep" {
		t.Fatalf("unexpected matches: %#v", matches)
	}
}
