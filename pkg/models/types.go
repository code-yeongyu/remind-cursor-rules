package models

// PostToolUseInput represents the input received from Claude Code via stdin.
type PostToolUseInput struct {
	SessionID      string    `json:"session_id"`
	ToolName       string    `json:"tool_name"`
	TranscriptPath string    `json:"transcript_path"`
	Cwd            string    `json:"cwd"`
	ToolInput      ToolInput `json:"tool_input"`
}

// ToolInput contains the file path information from the tool invocation.
type ToolInput struct {
	FilePath     string `json:"file_path"`
	NotebookPath string `json:"notebook_path"`
}

// GetFilePath returns the file path, preferring FilePath over NotebookPath.
func (t ToolInput) GetFilePath() string {
	if t.FilePath != "" {
		return t.FilePath
	}
	return t.NotebookPath
}

// RuleMetadata represents the YAML frontmatter of a rule file.
type RuleMetadata struct {
	Description string      `yaml:"description"`
	Globs       interface{} `yaml:"globs"`
	AlwaysApply bool        `yaml:"alwaysApply"`
}

// RuleInfo contains all information about a matched rule.
type RuleInfo struct {
	Path         string
	RelativePath string
	Distance     int
	Content      string
	Metadata     RuleMetadata
	MatchReason  string
}

// RuleCandidate represents a potential rule file with its distance score.
type RuleCandidate struct {
	Path     string
	Distance int
}

// TranscriptEntry represents a single entry in the transcript JSONL file.
type TranscriptEntry struct {
	Type    string            `json:"type"`
	Message TranscriptMessage `json:"message"`
}

// TranscriptMessage represents the message content in a transcript entry.
type TranscriptMessage struct {
	Role    string         `json:"role"`
	Content []ContentBlock `json:"content"`
}

// ContentBlock represents a content block in a transcript message.
type ContentBlock struct {
	Type  string        `json:"type"`
	Name  string        `json:"name"`
	Input ReadToolInput `json:"input"`
}

// ReadToolInput represents the input to a Read tool invocation.
type ReadToolInput struct {
	FilePath string `json:"file_path"`
}
