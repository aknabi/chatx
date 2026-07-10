package exportdata

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/aknabi/chatx/internal/model"
)

var conversationFilePattern = regexp.MustCompile(`(?i)^(conversations?|chat_history)([-_ ]?\d+)?\.json$`)

// Read loads conversations from an export ZIP, extracted directory, or JSON file.
func Read(path string) ([]model.Conversation, error) {
	if strings.TrimSpace(path) == "" {
		return nil, errors.New("missing --input")
	}

	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}

	var conversations []model.Conversation
	switch {
	case info.IsDir():
		conversations, err = readDirectory(path)
	case isZIP(path):
		conversations, err = readZIP(path)
	case strings.EqualFold(filepath.Ext(path), ".json"):
		conversations, err = readJSONFile(path)
	default:
		return nil, errors.New("input must be a ChatGPT export ZIP, extracted directory, or JSON file")
	}
	if err != nil {
		return nil, err
	}

	conversations = deduplicate(conversations)
	if len(conversations) == 0 {
		return nil, errors.New("no conversation records were found")
	}
	return conversations, nil
}

func readDirectory(root string) ([]model.Conversation, error) {
	var all []string
	var preferred []string

	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(path), ".json") {
			return nil
		}
		all = append(all, path)
		if conversationFilePattern.MatchString(filepath.Base(path)) {
			preferred = append(preferred, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	files := all
	if len(preferred) > 0 {
		files = preferred
	}
	sort.Strings(files)

	var conversations []model.Conversation
	for _, path := range files {
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return nil, readErr
		}
		found, parseErr := parseJSON(data, path)
		if parseErr != nil {
			return nil, parseErr
		}
		conversations = append(conversations, found...)
	}
	return conversations, nil
}

func readZIP(path string) ([]model.Conversation, error) {
	reader, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	var all []*zip.File
	var preferred []*zip.File
	for _, file := range reader.File {
		if file.FileInfo().IsDir() || !strings.EqualFold(filepath.Ext(file.Name), ".json") {
			continue
		}
		all = append(all, file)
		if conversationFilePattern.MatchString(filepath.Base(file.Name)) {
			preferred = append(preferred, file)
		}
	}

	files := all
	if len(preferred) > 0 {
		files = preferred
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Name < files[j].Name })

	var conversations []model.Conversation
	for _, file := range files {
		stream, openErr := file.Open()
		if openErr != nil {
			return nil, openErr
		}
		data, readErr := io.ReadAll(stream)
		closeErr := stream.Close()
		if readErr != nil {
			return nil, readErr
		}
		if closeErr != nil {
			return nil, closeErr
		}

		source := fmt.Sprintf("%s!/%s", path, file.Name)
		found, parseErr := parseJSON(data, source)
		if parseErr != nil {
			return nil, parseErr
		}
		conversations = append(conversations, found...)
	}
	return conversations, nil
}

func readJSONFile(path string) ([]model.Conversation, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return parseJSON(data, path)
}

func isZIP(path string) bool {
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	defer file.Close()

	header := make([]byte, 4)
	if _, err := io.ReadFull(file, header); err != nil {
		return false
	}
	return bytes.Equal(header, []byte{'P', 'K', 3, 4})
}

func parseJSON(data []byte, source string) ([]model.Conversation, error) {
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})

	var value any
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(&value); err != nil {
		return nil, fmt.Errorf("parse %s: %w", source, err)
	}

	var records []map[string]any
	findConversationRecords(value, &records)

	conversations := make([]model.Conversation, 0, len(records))
	for _, record := range records {
		rawJSON, err := json.Marshal(record)
		if err != nil {
			return nil, err
		}
		conversations = append(conversations, normalize(record, rawJSON, source))
	}
	return conversations, nil
}

func findConversationRecords(value any, records *[]map[string]any) {
	switch typed := value.(type) {
	case []any:
		for _, item := range typed {
			findConversationRecords(item, records)
		}
	case map[string]any:
		if looksLikeConversation(typed) {
			*records = append(*records, typed)
			return
		}
		for _, item := range typed {
			findConversationRecords(item, records)
		}
	}
}

func looksLikeConversation(record map[string]any) bool {
	title, hasTitle := record["title"].(string)
	if !hasTitle || strings.TrimSpace(title) == "" {
		return false
	}
	if _, ok := record["mapping"].(map[string]any); ok {
		return true
	}
	if _, ok := record["conversation_id"]; ok {
		return true
	}
	_, hasID := record["id"]
	_, hasCreateTime := record["create_time"]
	_, hasUpdateTime := record["update_time"]
	return hasID && (hasCreateTime || hasUpdateTime)
}

func normalize(record map[string]any, rawJSON json.RawMessage, source string) model.Conversation {
	id := stringValue(record["conversation_id"])
	if id == "" {
		id = stringValue(record["id"])
	}
	mapping, _ := record["mapping"].(map[string]any)

	return model.Conversation{
		Raw:           record,
		RawJSON:       rawJSON,
		Source:        source,
		Title:         stringValue(record["title"]),
		ID:            id,
		CreateTime:    record["create_time"],
		UpdateTime:    record["update_time"],
		CurrentNode:   stringValue(record["current_node"]),
		Mapping:       mapping,
		ProjectValues: detectProjectValues(record),
	}
}

// Project fields are not documented as a stable public export schema.
// Keep the heuristic narrow and report only values found under project-related keys.
func detectProjectValues(record map[string]any) []string {
	seen := map[string]bool{}
	var values []string

	add := func(value any) {
		text := strings.TrimSpace(stringValue(value))
		if text != "" && !seen[text] {
			seen[text] = true
			values = append(values, text)
		}
	}

	var visit func(value any, projectRelated bool, depth int)
	visit = func(value any, projectRelated bool, depth int) {
		if depth > 8 {
			return
		}

		switch typed := value.(type) {
		case map[string]any:
			for key, item := range typed {
				keyNormalized := strings.ToLower(strings.ReplaceAll(key, "-", "_"))
				related := projectRelated || strings.Contains(keyNormalized, "project")

				if strings.Contains(keyNormalized, "project") {
					switch child := item.(type) {
					case map[string]any:
						for _, likely := range []string{"name", "title", "id", "project_id", "slug"} {
							if value, ok := child[likely]; ok {
								add(value)
							}
						}
					case []any:
						for _, element := range child {
							switch element.(type) {
							case map[string]any, []any:
							default:
								add(element)
							}
						}
					default:
						add(child)
					}
				}

				if related {
					visit(item, true, depth+1)
				}
			}
		case []any:
			for _, item := range typed {
				visit(item, projectRelated, depth+1)
			}
		default:
			if projectRelated {
				add(typed)
			}
		}
	}

	visit(record, false, 0)
	sort.Strings(values)
	return values
}

func stringValue(value any) string {
	switch typed := value.(type) {
	case string:
		return typed
	case json.Number:
		return typed.String()
	case nil:
		return ""
	default:
		return fmt.Sprint(typed)
	}
}

func deduplicate(input []model.Conversation) []model.Conversation {
	seen := map[string]bool{}
	output := make([]model.Conversation, 0, len(input))

	for _, conversation := range input {
		key := conversation.ID
		if key == "" {
			key = fmt.Sprintf("%s|%v|%v", conversation.Title, conversation.CreateTime, conversation.UpdateTime)
		}
		if !seen[key] {
			seen[key] = true
			output = append(output, conversation)
		}
	}
	return output
}
