package model

import "encoding/json"

// Conversation is the normalized subset of a ChatGPT export record used by chatx.
// Raw and RawJSON are retained so JSON export can preserve the original record.
type Conversation struct {
	Raw           map[string]any
	RawJSON       json.RawMessage
	Source        string
	Title         string
	ID            string
	CreateTime    any
	UpdateTime    any
	CurrentNode   string
	Mapping       map[string]any
	ProjectValues []string
}

// Message is a renderable message on the selected conversation branch.
type Message struct {
	Role       string
	Text       string
	CreateTime any
}

// Summary is the stable machine-readable representation used by list, find, and timeline.
type Summary struct {
	Title    string   `json:"title"`
	ID       string   `json:"id,omitempty"`
	Projects []string `json:"projects,omitempty"`
	Created  string   `json:"created,omitempty"`
	Updated  string   `json:"updated,omitempty"`
	Messages int      `json:"messages"`
	Source   string   `json:"source"`
}

// SearchHit is returned by search and grep.
type SearchHit struct {
	ConversationTitle string `json:"conversation_title"`
	ConversationID    string `json:"conversation_id,omitempty"`
	Project           string `json:"project,omitempty"`
	Role              string `json:"role"`
	Timestamp         string `json:"timestamp,omitempty"`
	Match             string `json:"match"`
	Snippet           string `json:"snippet"`
}
