package bootstrap

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/aknabi/chatx/internal/conversation"
	"github.com/aknabi/chatx/internal/model"
	"github.com/aknabi/chatx/internal/render"
)

// Manifest selects source material and controls deterministic bootstrap output.
type Manifest struct {
	Name          string   `json:"name"`
	Project       string   `json:"project,omitempty"`
	Conversations []string `json:"conversations,omitempty"`
	Exclude       []string `json:"exclude,omitempty"`
	Files         []string `json:"files,omitempty"`
	IncludeSystem bool     `json:"include_system,omitempty"`
	Mode          string   `json:"mode,omitempty"`
}

// LoadManifest reads a JSON bootstrap manifest.
func LoadManifest(path string) (Manifest, error) {
	var manifest Manifest
	data, err := os.ReadFile(path)
	if err != nil {
		return manifest, err
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		return manifest, fmt.Errorf("parse manifest %s: %w", path, err)
	}
	return manifest, nil
}

// Select resolves a manifest into a deterministic conversation list.
func Select(all []model.Conversation, manifest Manifest) ([]model.Conversation, error) {
	selected := all
	if manifest.Project != "" {
		selected = conversation.Match(selected, conversation.Filter{Project: manifest.Project})
	}

	if len(manifest.Conversations) > 0 {
		candidates := selected
		selected = nil
		seen := map[string]bool{}

		for _, selector := range manifest.Conversations {
			match, err := conversation.RequireOne(
				conversation.Match(candidates, conversation.Filter{Query: selector}),
			)
			if err != nil {
				return nil, fmt.Errorf("conversation %q: %w", selector, err)
			}

			key := match.ID
			if key == "" {
				key = match.Title
			}
			if !seen[key] {
				seen[key] = true
				selected = append(selected, match)
			}
		}
	}

	if len(manifest.Exclude) > 0 {
		var kept []model.Conversation
		for _, item := range selected {
			excluded := false
			for _, selector := range manifest.Exclude {
				if len(conversation.Match([]model.Conversation{item}, conversation.Filter{Query: selector})) > 0 {
					excluded = true
					break
				}
			}
			if !excluded {
				kept = append(kept, item)
			}
		}
		selected = kept
	}

	if len(selected) == 0 {
		return nil, fmt.Errorf("bootstrap selection produced no conversations")
	}

	selected = conversation.Chronological(selected)
	return selected, nil
}

// Bundle returns one deterministic Markdown corpus.
func Bundle(name string, selected []model.Conversation, includeSystem bool) string {
	if strings.TrimSpace(name) == "" {
		name = "ChatGPT Bootstrap Sources"
	}

	var builder strings.Builder
	fmt.Fprintf(&builder, "# %s\n\n", name)
	fmt.Fprintf(&builder, "Generated deterministically by chatx from %d conversations.\n\n", len(selected))

	builder.WriteString("## Conversation Index\n\n")
	for _, item := range selected {
		fmt.Fprintf(&builder, "- %s", item.Title)
		if created := render.Timestamp(item.CreateTime); created != "" {
			fmt.Fprintf(&builder, " — %s", created)
		}
		builder.WriteString("\n")
	}

	builder.WriteString("\n---\n\n")
	for _, item := range selected {
		builder.WriteString(render.Markdown(item, includeSystem))
		builder.WriteString("\n---\n\n")
	}

	return strings.TrimSpace(builder.String()) + "\n"
}

// WritePromptPackage creates an agent-ready source package without AI synthesis.
func WritePromptPackage(outputDir string, manifest Manifest, selected []model.Conversation) error {
	if err := requireEmptyOutputDir(outputDir); err != nil {
		return err
	}
	if err := validateIncludedFileNames(manifest.Files); err != nil {
		return err
	}

	conversationDir := filepath.Join(outputDir, "conversations")
	if err := os.MkdirAll(conversationDir, 0o755); err != nil {
		return err
	}

	type sourceIndexEntry struct {
		Title    string   `json:"title"`
		ID       string   `json:"id,omitempty"`
		Projects []string `json:"projects,omitempty"`
		File     string   `json:"file"`
		Created  string   `json:"created,omitempty"`
	}

	var index []sourceIndexEntry
	for position, item := range selected {
		filename := fmt.Sprintf("%03d-%s", position+1, render.SafeFilename(item.Title, "md"))
		relative := filepath.Join("conversations", filename)
		destination := filepath.Join(outputDir, relative)

		if err := os.WriteFile(destination, []byte(render.Markdown(item, manifest.IncludeSystem)), 0o644); err != nil {
			return err
		}

		index = append(index, sourceIndexEntry{
			Title:    item.Title,
			ID:       item.ID,
			Projects: item.ProjectValues,
			File:     filepath.ToSlash(relative),
			Created:  render.Timestamp(item.CreateTime),
		})
	}

	if len(manifest.Files) > 0 {
		filesDir := filepath.Join(outputDir, "files")
		if err := os.MkdirAll(filesDir, 0o755); err != nil {
			return err
		}

		for _, sourcePath := range manifest.Files {
			data, err := os.ReadFile(sourcePath)
			if err != nil {
				return fmt.Errorf("include file %s: %w", sourcePath, err)
			}
			destination := filepath.Join(filesDir, filepath.Base(sourcePath))
			if err := os.WriteFile(destination, data, 0o644); err != nil {
				return err
			}
		}
	}

	if err := writeJSON(filepath.Join(outputDir, "source-index.json"), index); err != nil {
		return err
	}
	if err := writeJSON(filepath.Join(outputDir, "manifest.json"), manifest); err != nil {
		return err
	}

	return os.WriteFile(
		filepath.Join(outputDir, "INSTRUCTIONS.md"),
		[]byte(synthesisInstructions),
		0o644,
	)
}

func requireEmptyOutputDir(path string) error {
	entries, err := os.ReadDir(path)
	if err == nil {
		if len(entries) > 0 {
			return fmt.Errorf("bootstrap output directory %s is not empty", path)
		}
		return nil
	}
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

func validateIncludedFileNames(paths []string) error {
	seen := map[string]string{}
	for _, path := range paths {
		base := filepath.Base(path)
		key := strings.ToLower(base)
		if previous, exists := seen[key]; exists {
			return fmt.Errorf(
				"included files %q and %q have the same destination name %q",
				previous,
				path,
				base,
			)
		}
		seen[key] = path
	}
	return nil
}

func writeJSON(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o644)
}

const synthesisInstructions = `# Bootstrap Synthesis Instructions

Create a new BOOTSTRAP.md from the supplied sources.

Requirements:

- Preserve current decisions, architecture, constraints, terminology, and unresolved questions.
- Prefer later decisions over earlier superseded ones.
- Separate confirmed decisions from tentative ideas.
- Record rejected approaches only when they explain the current design.
- Do not invent missing details.
- Cite source conversation filenames where useful.
- Keep the final document usable by a coding agent starting with no prior context.

Suggested sections:

1. Project purpose
2. Current architecture
3. Product decisions
4. Data models and terminology
5. Development conventions
6. Active work
7. Open questions
8. Rejected or superseded approaches
9. Source index
`
