package render

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/aknabi/chatx/internal/conversation"
	"github.com/aknabi/chatx/internal/model"
)

var unsafeFilenameCharacters = regexp.MustCompile(`[<>:"/\\|?*\x00-\x1f]`)

// Markdown renders the active branch of a conversation.
func Markdown(item model.Conversation, includeSystem bool) string {
	var builder strings.Builder

	title := item.Title
	if title == "" {
		title = "Untitled conversation"
	}
	fmt.Fprintf(&builder, "# %s\n\n", title)

	if item.ID != "" {
		fmt.Fprintf(&builder, "- Conversation ID: `%s`\n", item.ID)
	}
	if len(item.ProjectValues) > 0 {
		fmt.Fprintf(&builder, "- Project metadata: %s\n", strings.Join(item.ProjectValues, ", "))
	}
	if created := Timestamp(item.CreateTime); created != "" {
		fmt.Fprintf(&builder, "- Created: %s\n", created)
	}
	if updated := Timestamp(item.UpdateTime); updated != "" {
		fmt.Fprintf(&builder, "- Updated: %s\n", updated)
	}
	fmt.Fprintf(&builder, "- Export source: `%s`\n\n---\n\n", item.Source)

	messages := conversation.ActiveMessages(item, includeSystem)
	if len(messages) == 0 {
		builder.WriteString("_No renderable messages were found in this conversation record._\n")
		return builder.String()
	}

	for _, message := range messages {
		fmt.Fprintf(&builder, "## %s", message.Role)
		if created := Timestamp(message.CreateTime); created != "" {
			fmt.Fprintf(&builder, " — %s", created)
		}
		fmt.Fprintf(&builder, "\n\n%s\n\n", message.Text)
	}

	return strings.TrimSpace(builder.String()) + "\n"
}

// Timestamp formats common export timestamp representations as UTC RFC3339.
func Timestamp(value any) string {
	if value == nil {
		return ""
	}

	var seconds float64
	switch typed := value.(type) {
	case float64:
		seconds = typed
	case json.Number:
		seconds, _ = typed.Float64()
	case int:
		seconds = float64(typed)
	case int64:
		seconds = float64(typed)
	default:
		return fmt.Sprint(typed)
	}

	if seconds <= 0 {
		return ""
	}
	whole := int64(seconds)
	nanos := int64((seconds - float64(whole)) * 1e9)
	return time.Unix(whole, nanos).UTC().Format(time.RFC3339Nano)
}

// SafeFilename converts a title into a portable filename.
func SafeFilename(title, extension string) string {
	name := unsafeFilenameCharacters.ReplaceAllString(title, "_")
	name = strings.Trim(name, " .")
	name = strings.Join(strings.Fields(name), " ")
	if name == "" {
		name = "conversation"
	}
	if len(name) > 180 {
		name = name[:180]
	}
	return name + "." + extension
}
