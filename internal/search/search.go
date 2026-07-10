package search

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/aknabi/chatx/internal/conversation"
	"github.com/aknabi/chatx/internal/model"
	"github.com/aknabi/chatx/internal/render"
)

// Options controls content search behavior.
type Options struct {
	Query         string
	Project       string
	Regex         bool
	CaseSensitive bool
}

// Messages searches active message content across selected conversations.
func Messages(all []model.Conversation, options Options) ([]model.SearchHit, error) {
	if options.Query == "" {
		return nil, fmt.Errorf("missing --query")
	}

	pattern, err := compilePattern(options)
	if err != nil {
		return nil, err
	}

	selected := conversation.Match(all, conversation.Filter{Project: options.Project})
	var hits []model.SearchHit

	for _, item := range selected {
		for _, message := range conversation.ActiveMessages(item, true) {
			matched := matchText(message.Text, options, pattern)
			if matched == "" {
				continue
			}

			hits = append(hits, model.SearchHit{
				ConversationTitle: item.Title,
				ConversationID:    item.ID,
				Project:           strings.Join(item.ProjectValues, ", "),
				Role:              message.Role,
				Timestamp:         render.Timestamp(message.CreateTime),
				Match:             matched,
				Snippet:           snippet(message.Text, matched, 180),
			})
		}
	}
	return hits, nil
}

func compilePattern(options Options) (*regexp.Regexp, error) {
	expression := options.Query
	if !options.Regex {
		expression = regexp.QuoteMeta(expression)
	}
	if !options.CaseSensitive {
		expression = "(?i)" + expression
	}
	return regexp.Compile(expression)
}

func matchText(text string, _ Options, pattern *regexp.Regexp) string {
	return pattern.FindString(text)
}

func snippet(text, matched string, width int) string {
	textRunes := []rune(text)
	matchedRunes := []rune(matched)
	index := runeIndexFold(textRunes, matchedRunes)
	if index < 0 {
		index = 0
	}

	start := index - width/2
	if start < 0 {
		start = 0
	}
	end := start + width
	if end > len(textRunes) {
		end = len(textRunes)
	}

	result := strings.ReplaceAll(string(textRunes[start:end]), "\n", " ")
	if start > 0 {
		result = "…" + result
	}
	if end < len(textRunes) {
		result += "…"
	}
	return result
}

func runeIndexFold(text, query []rune) int {
	if len(query) == 0 {
		return 0
	}
	for start := 0; start+len(query) <= len(text); start++ {
		if strings.EqualFold(string(text[start:start+len(query)]), string(query)) {
			return start
		}
	}
	return -1
}
