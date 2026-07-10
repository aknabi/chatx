package app

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/aknabi/chatx/internal/exportdata"
	searchpkg "github.com/aknabi/chatx/internal/search"
)

func runSearch(args []string, out io.Writer, grepMode bool) error {
	name := "search"
	defaultFormat := "text"
	description := "Searches message bodies and prints readable snippets."
	if grepMode {
		name = "grep"
		defaultFormat = "json"
		description = "Searches message bodies with script-friendly output."
	}

	help := fmt.Sprintf(`Purpose:
  %s

Usage:
  chatx %s --input PATH --query TEXT [--project NAME] [--regex]
              [--case-sensitive] [--format text|json]

Examples:
  chatx %s --input chatgpt-export.zip --query "standing water"
  chatx %s --input chatgpt-export.zip --query "Merivo(box|line)" --regex
  chatx %s --input chatgpt-export.zip --query "ExactCase" --case-sensitive

Notes:
  search defaults to readable text. grep defaults to JSON for scripts.

Related:
  find, export
`, description, name, name, name, name)
	if requestedHelp(args, help, out) {
		return nil
	}

	flags := newFlagSet(name)
	input := flags.String("input", "", "export ZIP, directory, or JSON file")
	query := flags.String("query", "", "message-content query")
	project := flags.String("project", "", "project name or ID")
	regexMode := flags.Bool("regex", false, "treat query as a regular expression")
	caseSensitive := flags.Bool("case-sensitive", false, "use case-sensitive matching")
	format := flags.String("format", defaultFormat, "text or json")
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
	hits, err := searchpkg.Messages(all, searchpkg.Options{
		Query:         *query,
		Project:       *project,
		Regex:         *regexMode,
		CaseSensitive: *caseSensitive,
	})
	if err != nil {
		return err
	}
	if len(hits) == 0 {
		return errors.New("no content matches were found")
	}

	if strings.EqualFold(*format, "json") {
		return writeJSON(out, hits)
	}
	for _, hit := range hits {
		fmt.Fprintf(out, "%s — %s\n", hit.ConversationTitle, hit.Role)
		if hit.Project != "" {
			fmt.Fprintf(out, "  project: %s\n", hit.Project)
		}
		fmt.Fprintf(out, "  %s\n\n", hit.Snippet)
	}
	return nil
}
