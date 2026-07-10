package app

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/aknabi/chatx/internal/conversation"
	"github.com/aknabi/chatx/internal/model"
	"github.com/aknabi/chatx/internal/render"
)

func printSummaries(out io.Writer, items []model.Conversation, format string) error {
	summaries := make([]model.Summary, 0, len(items))
	for _, item := range items {
		summaries = append(summaries, model.Summary{
			Title:    item.Title,
			ID:       item.ID,
			Projects: item.ProjectValues,
			Created:  render.Timestamp(item.CreateTime),
			Updated:  render.Timestamp(item.UpdateTime),
			Messages: len(conversation.ActiveMessages(item, true)),
			Source:   item.Source,
		})
	}

	if strings.EqualFold(format, "json") {
		return writeJSON(out, summaries)
	}
	for _, summary := range summaries {
		fmt.Fprintln(out, summary.Title)
		if len(summary.Projects) > 0 {
			fmt.Fprintf(out, "  project values: %s\n", strings.Join(summary.Projects, ", "))
		}
		if summary.Created != "" {
			fmt.Fprintf(out, "  created: %s\n", summary.Created)
		}
		if summary.ID != "" {
			fmt.Fprintf(out, "  id: %s\n", summary.ID)
		}
		fmt.Fprintf(out, "  messages: %d\n", summary.Messages)
	}
	return nil
}

func writeJSON(out io.Writer, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	fmt.Fprintln(out, string(data))
	return nil
}
