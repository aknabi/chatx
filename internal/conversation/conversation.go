package conversation

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/aknabi/chatx/internal/model"
)

// Filter describes conversation-level selection.
type Filter struct {
	Query   string
	Project string
	ID      string
	Exact   bool
}

// Match applies conversation title, project, and ID filters.
func Match(all []model.Conversation, filter Filter) []model.Conversation {
	var matches []model.Conversation

	for _, conversation := range all {
		if filter.ID != "" && normalize(conversation.ID) != normalize(filter.ID) {
			continue
		}
		if filter.Query != "" && !textMatches(conversation.Title, filter.Query, filter.Exact) {
			continue
		}
		if filter.Project != "" && !matchesProject(conversation, filter.Project, filter.Exact) {
			continue
		}
		matches = append(matches, conversation)
	}

	sort.SliceStable(matches, func(i, j int) bool {
		return strings.ToLower(matches[i].Title) < strings.ToLower(matches[j].Title)
	})
	return matches
}

// RequireOne enforces the rule that commands selecting a single conversation never guess.
func RequireOne(matches []model.Conversation) (model.Conversation, error) {
	switch len(matches) {
	case 0:
		return model.Conversation{}, fmt.Errorf("no matching conversation was found")
	case 1:
		return matches[0], nil
	default:
		var candidates []string
		for _, match := range matches {
			project := "(none detected)"
			if len(match.ProjectValues) > 0 {
				project = strings.Join(match.ProjectValues, ", ")
			}
			candidates = append(candidates, fmt.Sprintf("  - %s [project: %s]", match.Title, project))
		}
		return model.Conversation{}, fmt.Errorf(
			"%d conversations matched; refusing to guess:\n%s",
			len(matches),
			strings.Join(candidates, "\n"),
		)
	}
}

// ActiveMessages returns messages on the branch ending at current_node.
// If branch links are unavailable, it falls back to chronological ordering.
func ActiveMessages(conversation model.Conversation, includeSystem bool) []model.Message {
	nodes := activeBranchNodes(conversation)
	var messages []model.Message

	for _, node := range nodes {
		message, _ := node["message"].(map[string]any)
		if message == nil {
			continue
		}

		role := roleLabel(message)
		if !includeSystem && (role == "System" || role == "Tool") {
			continue
		}

		text := strings.TrimSpace(contentText(message["content"]))
		if text == "" {
			continue
		}

		messages = append(messages, model.Message{
			Role:       role,
			Text:       text,
			CreateTime: message["create_time"],
		})
	}

	return messages
}

// Chronological returns conversations ordered by create_time.
func Chronological(all []model.Conversation) []model.Conversation {
	output := append([]model.Conversation(nil), all...)
	sort.SliceStable(output, func(i, j int) bool {
		return numericTime(output[i].CreateTime) < numericTime(output[j].CreateTime)
	})
	return output
}

func matchesProject(conversation model.Conversation, project string, exact bool) bool {
	for _, value := range conversation.ProjectValues {
		if textMatches(value, project, exact) {
			return true
		}
	}
	return false
}

func normalize(value string) string {
	return strings.Join(strings.Fields(strings.ToLower(value)), " ")
}

func textMatches(actual, wanted string, exact bool) bool {
	left := normalize(actual)
	right := normalize(wanted)
	if exact {
		return left == right
	}
	return strings.Contains(left, right)
}

func activeBranchNodes(conversation model.Conversation) []map[string]any {
	if len(conversation.Mapping) == 0 {
		return nil
	}

	current := conversation.CurrentNode
	visited := map[string]bool{}
	var chain []map[string]any

	for current != "" && !visited[current] {
		visited[current] = true
		rawNode, ok := conversation.Mapping[current]
		if !ok {
			break
		}
		node, ok := rawNode.(map[string]any)
		if !ok {
			break
		}
		chain = append(chain, node)
		current, _ = node["parent"].(string)
	}

	if len(chain) > 0 {
		reverse(chain)
		return chain
	}

	var nodes []map[string]any
	for _, rawNode := range conversation.Mapping {
		node, ok := rawNode.(map[string]any)
		if !ok {
			continue
		}
		if message, ok := node["message"].(map[string]any); ok && message != nil {
			nodes = append(nodes, node)
		}
	}

	sort.SliceStable(nodes, func(i, j int) bool {
		return nodeTime(nodes[i]) < nodeTime(nodes[j])
	})
	return nodes
}

func reverse(values []map[string]any) {
	for left, right := 0, len(values)-1; left < right; left, right = left+1, right-1 {
		values[left], values[right] = values[right], values[left]
	}
}

func nodeTime(node map[string]any) float64 {
	message, _ := node["message"].(map[string]any)
	if message == nil {
		return 0
	}
	return numericTime(message["create_time"])
}

func numericTime(value any) float64 {
	switch typed := value.(type) {
	case float64:
		return typed
	case json.Number:
		number, _ := typed.Float64()
		return number
	case int:
		return float64(typed)
	case int64:
		return float64(typed)
	default:
		return 0
	}
}

func roleLabel(message map[string]any) string {
	author, _ := message["author"].(map[string]any)
	role, _ := author["role"].(string)

	switch role {
	case "user":
		return "User"
	case "assistant":
		return "Assistant"
	case "system":
		return "System"
	case "tool":
		return "Tool"
	case "":
		return "Unknown"
	default:
		return strings.ToUpper(role[:1]) + role[1:]
	}
}

func contentText(content any) string {
	switch typed := content.(type) {
	case nil:
		return ""
	case string:
		return typed
	case []any:
		var rendered []string
		for _, item := range typed {
			if text := contentText(item); text != "" {
				rendered = append(rendered, text)
			}
		}
		return strings.Join(rendered, "\n")
	case map[string]any:
		if parts, ok := typed["parts"].([]any); ok {
			return contentText(parts)
		}
		for _, key := range []string{"text", "result", "content", "caption", "name"} {
			if value, ok := typed[key]; ok {
				return contentText(value)
			}
		}
		contentType, _ := typed["content_type"].(string)
		if contentType != "" {
			return "[" + contentType + "]"
		}
		return ""
	default:
		return fmt.Sprint(typed)
	}
}
