package core

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGetAlreadyReadRulePaths_EmptyPath(t *testing.T) {
	// #given
	transcriptPath := ""

	// #when
	result := GetAlreadyReadRulePaths(transcriptPath)

	// #then
	if len(result) != 0 {
		t.Errorf("expected empty map, got %d entries", len(result))
	}
}

func TestGetAlreadyReadRulePaths_NonexistentFile(t *testing.T) {
	// #given
	transcriptPath := "/nonexistent/transcript.jsonl"

	// #when
	result := GetAlreadyReadRulePaths(transcriptPath)

	// #then
	if len(result) != 0 {
		t.Errorf("expected empty map, got %d entries", len(result))
	}
}

func TestGetAlreadyReadRulePaths_ValidTranscript(t *testing.T) {
	// #given
	tempDir := t.TempDir()
	transcriptPath := filepath.Join(tempDir, "transcript.jsonl")
	content := `{"type":"assistant","message":{"role":"assistant","content":[{"type":"tool_use","name":"Read","input":{"file_path":"/project/.cursor/rules/test.md"}}]}}
{"type":"user","message":{"role":"user","content":[{"type":"text","text":"hello"}]}}
{"type":"assistant","message":{"role":"assistant","content":[{"type":"tool_use","name":"Read","input":{"file_path":"/project/src/main.go"}}]}}
`
	os.WriteFile(transcriptPath, []byte(content), 0644)

	// #when
	result := GetAlreadyReadRulePaths(transcriptPath)

	// #then
	if len(result) != 1 {
		t.Errorf("expected 1 entry (only .md file), got %d entries", len(result))
	}
}

func TestGetAlreadyReadRulePaths_EmptyTranscript(t *testing.T) {
	// #given
	tempDir := t.TempDir()
	transcriptPath := filepath.Join(tempDir, "transcript.jsonl")
	os.WriteFile(transcriptPath, []byte(""), 0644)

	// #when
	result := GetAlreadyReadRulePaths(transcriptPath)

	// #then
	if len(result) != 0 {
		t.Errorf("expected empty map, got %d entries", len(result))
	}
}
