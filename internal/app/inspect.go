package app

import (
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/aknabi/chatx/internal/conversation"
	"github.com/aknabi/chatx/internal/exportdata"
)

func runList(args []string, out io.Writer) error {
	const help = `Purpose:
  List conversations in an export.

Usage:
  chatx list --input PATH [--project NAME] [--format text|json]

Examples:
  chatx list --input chatgpt-export.zip
  chatx list --input chatgpt-export.zip --project "Workshop"
  chatx list --input chatgpt-export.zip --format json

Notes:
  Project filtering works only when project metadata exists in the export.

Related:
  find, timeline, projects
`
	if requestedHelp(args, help, out) {
		return nil
	}
	flags := newFlagSet("list")
	input := flags.String("input", "", "export ZIP, directory, or JSON file")
	project := flags.String("project", "", "project name or ID")
	format := flags.String("format", "text", "text or json")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if err := validateTextOrJSON(*format); err != nil {
		return err
	}
	all, err := exportdata.Read(*input)
	if err != nil {
		return err
	}
	return printSummaries(out, conversation.Match(all, conversation.Filter{Project: *project}), *format)
}

func runFind(args []string, out io.Writer) error {
	const help = `Purpose:
  Find conversations by title and conversation-level metadata.

Usage:
  chatx find --input PATH --query TEXT [--project NAME] [--exact] [--format text|json]

Examples:
  chatx find --input chatgpt-export.zip --query "Utility Knife"
  chatx find --input chatgpt-export.zip --query "Utility Knife Evaluation" --exact
  chatx find --input chatgpt-export.zip --query "Cabinet" --format json

Notes:
  find never searches message bodies. Use search or grep for message content.

Related:
  list, search, grep, export
`
	if requestedHelp(args, help, out) {
		return nil
	}
	flags := newFlagSet("find")
	input := flags.String("input", "", "export ZIP, directory, or JSON file")
	query := flags.String("query", "", "title fragment or exact title")
	project := flags.String("project", "", "project name or ID")
	exact := flags.Bool("exact", false, "require exact matching")
	format := flags.String("format", "text", "text or json")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *query == "" {
		return errors.New("missing --query")
	}
	if err := validateTextOrJSON(*format); err != nil {
		return err
	}
	all, err := exportdata.Read(*input)
	if err != nil {
		return err
	}
	matches := conversation.Match(all, conversation.Filter{
		Query:   *query,
		Project: *project,
		Exact:   *exact,
	})
	if len(matches) == 0 {
		return errors.New("no matching conversation was found")
	}
	return printSummaries(out, matches, *format)
}

func runStats(args []string, out io.Writer) error {
	const help = `Purpose:
  Show summary statistics for an export.

Usage:
  chatx stats --input PATH [--format text|json]

Examples:
  chatx stats --input chatgpt-export.zip
  chatx stats --input chatgpt-export.zip --format json

Related:
  list, projects, timeline
`
	if requestedHelp(args, help, out) {
		return nil
	}
	flags := newFlagSet("stats")
	input := flags.String("input", "", "export ZIP, directory, or JSON file")
	format := flags.String("format", "text", "text or json")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if err := validateTextOrJSON(*format); err != nil {
		return err
	}
	all, err := exportdata.Read(*input)
	if err != nil {
		return err
	}
	projects := map[string]bool{}
	messages := 0
	for _, item := range all {
		for _, project := range item.ProjectValues {
			projects[project] = true
		}
		messages += len(conversation.ActiveMessages(item, true))
	}
	result := map[string]int{
		"conversations":       len(all),
		"detected_projects":   len(projects),
		"renderable_messages": messages,
	}
	if strings.EqualFold(*format, "json") {
		return writeJSON(out, result)
	}
	fmt.Fprintf(out, "Conversations: %d\n", len(all))
	fmt.Fprintf(out, "Detected project values: %d\n", len(projects))
	fmt.Fprintf(out, "Renderable messages: %d\n", messages)
	return nil
}

func runProjects(args []string, out io.Writer) error {
	const help = `Purpose:
  List project-related values actually present in the export.

Usage:
  chatx projects --input PATH [--format text|json]

Examples:
  chatx projects --input chatgpt-export.zip
  chatx projects --input chatgpt-export.zip --format json

Notes:
  Output may contain project names, IDs, or slugs. chatx does not infer project membership.

Related:
  list, timeline, export-all, bootstrap
`
	if requestedHelp(args, help, out) {
		return nil
	}
	flags := newFlagSet("projects")
	input := flags.String("input", "", "export ZIP, directory, or JSON file")
	format := flags.String("format", "text", "text or json")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if err := validateTextOrJSON(*format); err != nil {
		return err
	}
	all, err := exportdata.Read(*input)
	if err != nil {
		return err
	}
	projects := map[string][]string{}
	for _, item := range all {
		for _, project := range item.ProjectValues {
			projects[project] = append(projects[project], item.Title)
		}
	}
	if strings.EqualFold(*format, "json") {
		return writeJSON(out, projects)
	}
	names := make([]string, 0, len(projects))
	for name := range projects {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		fmt.Fprintln(out, name)
		for _, title := range projects[name] {
			fmt.Fprintf(out, "  - %s\n", title)
		}
	}
	return nil
}

func runTimeline(args []string, out io.Writer) error {
	const help = `Purpose:
  Show conversations in chronological order.

Usage:
  chatx timeline --input PATH [--project NAME] [--format text|json]

Examples:
  chatx timeline --input chatgpt-export.zip
  chatx timeline --input chatgpt-export.zip --project "Workshop"
  chatx timeline --input chatgpt-export.zip --format json

Related:
  list, projects
`
	if requestedHelp(args, help, out) {
		return nil
	}
	flags := newFlagSet("timeline")
	input := flags.String("input", "", "export ZIP, directory, or JSON file")
	project := flags.String("project", "", "project name or ID")
	format := flags.String("format", "text", "text or json")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if err := validateTextOrJSON(*format); err != nil {
		return err
	}
	all, err := exportdata.Read(*input)
	if err != nil {
		return err
	}
	selected := conversation.Match(all, conversation.Filter{Project: *project})
	return printSummaries(out, conversation.Chronological(selected), *format)
}

func validateTextOrJSON(format string) error {
	switch strings.ToLower(format) {
	case "text", "json":
		return nil
	default:
		return fmt.Errorf("unsupported format %q; use text or json", format)
	}
}
