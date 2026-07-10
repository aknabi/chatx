package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/aknabi/chatx/internal/conversation"
	"github.com/aknabi/chatx/internal/exportdata"
	"github.com/aknabi/chatx/internal/model"
	"github.com/aknabi/chatx/internal/render"
)

func runExport(args []string, out io.Writer) error {
	const help = `Purpose:
  Export exactly one conversation as Markdown or JSON.

Usage:
  chatx export --input PATH (--query TEXT | --id ID) [--project NAME] [--exact]
               [--format md|json] [--output PATH] [--include-system]

Examples:
  chatx export --input chatgpt-export.zip --query "Utility Knife"
  chatx export --input chatgpt-export.zip --id CONVERSATION_ID --format json
  chatx export --input chatgpt-export.zip --query "Utility Knife" --output utility-knife.md

Safety:
  Zero matches fail. Multiple matches list candidates and fail. chatx never guesses.

Related:
  find, export-all
`
	if requestedHelp(args, help, out) {
		return nil
	}

	flags := newFlagSet("export")
	input := flags.String("input", "", "export ZIP, directory, or JSON file")
	query := flags.String("query", "", "title fragment")
	id := flags.String("id", "", "conversation ID")
	project := flags.String("project", "", "project name or ID")
	exact := flags.Bool("exact", false, "require exact matching")
	format := flags.String("format", "md", "md or json")
	output := flags.String("output", "", "output file or directory")
	includeSystem := flags.Bool("include-system", false, "include system and tool messages")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *query == "" && *id == "" {
		return errors.New("provide --query or --id")
	}
	if err := validateConversationFormat(*format); err != nil {
		return err
	}

	all, err := exportdata.Read(*input)
	if err != nil {
		return err
	}
	item, err := conversation.RequireOne(conversation.Match(all, conversation.Filter{
		Query:   *query,
		Project: *project,
		ID:      *id,
		Exact:   *exact,
	}))
	if err != nil {
		return err
	}

	path, err := writeConversation(item, *format, *output, *includeSystem)
	if err != nil {
		return err
	}
	fmt.Fprintln(out, path)
	return nil
}

func runExportAll(args []string, out io.Writer) error {
	const help = `Purpose:
  Export every conversation selected by project and/or title query.

Usage:
  chatx export-all --input PATH --output DIR [--project NAME] [--query TEXT]
                   [--format md|json] [--include-system]

Examples:
  chatx export-all --input chatgpt-export.zip --output ./conversations
  chatx export-all --input chatgpt-export.zip --project "Workshop" --output ./workshop
  chatx export-all --input chatgpt-export.zip --query "Cabinet" --format json --output ./cabinet-json

Related:
  export, projects
`
	if requestedHelp(args, help, out) {
		return nil
	}

	flags := newFlagSet("export-all")
	input := flags.String("input", "", "export ZIP, directory, or JSON file")
	output := flags.String("output", "", "output directory")
	project := flags.String("project", "", "project name or ID")
	query := flags.String("query", "", "title fragment")
	format := flags.String("format", "md", "md or json")
	includeSystem := flags.Bool("include-system", false, "include system and tool messages")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *output == "" {
		return errors.New("missing --output")
	}
	if err := validateConversationFormat(*format); err != nil {
		return err
	}

	all, err := exportdata.Read(*input)
	if err != nil {
		return err
	}
	selected := conversation.Match(all, conversation.Filter{Project: *project, Query: *query})
	if len(selected) == 0 {
		return errors.New("selection produced no conversations")
	}
	if err := ensureUniqueOutputNames(selected, *format); err != nil {
		return err
	}
	if err := os.MkdirAll(*output, 0o755); err != nil {
		return err
	}
	for _, item := range selected {
		if _, err := writeConversation(item, *format, *output, *includeSystem); err != nil {
			return err
		}
	}
	fmt.Fprintf(out, "Exported %d conversations to %s\n", len(selected), *output)
	return nil
}

func validateConversationFormat(format string) error {
	switch strings.ToLower(format) {
	case "md", "markdown", "json":
		return nil
	default:
		return fmt.Errorf("unsupported format %q; use md or json", format)
	}
}

func ensureUniqueOutputNames(items []model.Conversation, format string) error {
	extension := "md"
	if strings.EqualFold(format, "json") {
		extension = "json"
	}
	seen := map[string]string{}
	for _, item := range items {
		name := render.SafeFilename(item.Title, extension)
		key := strings.ToLower(name)
		if previous, ok := seen[key]; ok {
			return fmt.Errorf(
				"bulk export filename collision: %q and %q both map to %q",
				previous,
				item.Title,
				name,
			)
		}
		seen[key] = item.Title
	}
	return nil
}

func writeConversation(item model.Conversation, format, output string, includeSystem bool) (string, error) {
	extension := "md"
	var data []byte

	switch strings.ToLower(format) {
	case "md", "markdown":
		data = []byte(render.Markdown(item, includeSystem))
	case "json":
		extension = "json"
		var pretty any
		if err := json.Unmarshal(item.RawJSON, &pretty); err != nil {
			return "", err
		}
		var err error
		data, err = json.MarshalIndent(pretty, "", "  ")
		if err != nil {
			return "", err
		}
		data = append(data, '\n')
	default:
		return "", fmt.Errorf("unsupported format %q; use md or json", format)
	}

	destination := output
	if destination == "" {
		destination = render.SafeFilename(item.Title, extension)
	} else if info, err := os.Stat(destination); err == nil && info.IsDir() {
		destination = filepath.Join(destination, render.SafeFilename(item.Title, extension))
	} else if strings.HasSuffix(destination, string(os.PathSeparator)) {
		if err := os.MkdirAll(destination, 0o755); err != nil {
			return "", err
		}
		destination = filepath.Join(destination, render.SafeFilename(item.Title, extension))
	}

	if parent := filepath.Dir(destination); parent != "." {
		if err := os.MkdirAll(parent, 0o755); err != nil {
			return "", err
		}
	}
	if err := os.WriteFile(destination, data, 0o644); err != nil {
		return "", err
	}

	absolute, err := filepath.Abs(destination)
	if err != nil {
		return destination, nil
	}
	return absolute, nil
}
