package core

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/code-yeongyu/remind-cursor-rules/pkg/models"
)

func TestFindProjectRoot(t *testing.T) {
	// #given
	tempDir := t.TempDir()
	gitDir := filepath.Join(tempDir, ".git")
	os.Mkdir(gitDir, 0755)

	// #when
	result := FindProjectRoot(tempDir)

	// #then
	if result != tempDir {
		t.Errorf("expected %s, got %s", tempDir, result)
	}
}

func TestFindProjectRoot_NoMarker(t *testing.T) {
	// #given
	tempDir := t.TempDir()

	// #when
	result := FindProjectRoot(tempDir)

	// #then
	if result != tempDir {
		t.Errorf("expected %s (cwd fallback), got %s", tempDir, result)
	}
}

func TestParseFrontmatter(t *testing.T) {
	// #given
	content := `---
description: Test rule
alwaysApply: true
globs:
  - "*.go"
  - "*.ts"
---
This is the rule content.
`

	// #when
	metadata := ParseFrontmatter(content)

	// #then
	if metadata.Description != "Test rule" {
		t.Errorf("expected description 'Test rule', got '%s'", metadata.Description)
	}
	if !metadata.AlwaysApply {
		t.Error("expected alwaysApply to be true")
	}
}

func TestParseFrontmatter_NoFrontmatter(t *testing.T) {
	// #given
	content := "This is just plain content without frontmatter."

	// #when
	metadata := ParseFrontmatter(content)

	// #then
	if metadata.Description != "" {
		t.Errorf("expected empty description, got '%s'", metadata.Description)
	}
	if metadata.AlwaysApply {
		t.Error("expected alwaysApply to be false")
	}
}

func TestGetGlobs_StringValue(t *testing.T) {
	// #given
	metadata := models.RuleMetadata{
		Globs: "*.go, *.ts, *.py",
	}

	// #when
	globs := GetGlobs(metadata)

	// #then
	if len(globs) != 3 {
		t.Errorf("expected 3 globs, got %d", len(globs))
	}
	if globs[0] != "*.go" {
		t.Errorf("expected '*.go', got '%s'", globs[0])
	}
}

func TestGetGlobs_ArrayValue(t *testing.T) {
	// #given
	metadata := models.RuleMetadata{
		Globs: []any{"*.go", "*.ts"},
	}

	// #when
	globs := GetGlobs(metadata)

	// #then
	if len(globs) != 2 {
		t.Errorf("expected 2 globs, got %d", len(globs))
	}
}

func TestGetGlobs_NilValue(t *testing.T) {
	// #given
	metadata := models.RuleMetadata{}

	// #when
	globs := GetGlobs(metadata)

	// #then
	if globs != nil {
		t.Errorf("expected nil, got %v", globs)
	}
}

func TestShouldApply_AlwaysApply(t *testing.T) {
	// #given
	metadata := models.RuleMetadata{AlwaysApply: true}

	// #when
	reason := ShouldApply(metadata, "/some/file.go", "/some")

	// #then
	if reason != "alwaysApply" {
		t.Errorf("expected 'alwaysApply', got '%s'", reason)
	}
}

func TestShouldApply_GlobMatch(t *testing.T) {
	// #given
	metadata := models.RuleMetadata{
		Globs: []any{"*.go"},
	}

	// #when
	reason := ShouldApply(metadata, "/project/main.go", "/project")

	// #then
	if reason == "" {
		t.Error("expected glob match, got empty string")
	}
}

func TestShouldApply_NoMatch(t *testing.T) {
	// #given
	metadata := models.RuleMetadata{
		Globs: []any{"*.py"},
	}

	// #when
	reason := ShouldApply(metadata, "/project/main.go", "/project")

	// #then
	if reason != "" {
		t.Errorf("expected empty string, got '%s'", reason)
	}
}

func TestIsRuleFile(t *testing.T) {
	// #given
	tempDir := t.TempDir()
	cursorRulesDir := filepath.Join(tempDir, ".cursor", "rules")
	os.MkdirAll(cursorRulesDir, 0755)
	ruleFile := filepath.Join(cursorRulesDir, "test.md")
	os.WriteFile(ruleFile, []byte("test"), 0644)

	// #when
	result := IsRuleFile(ruleFile, tempDir, "/nonexistent")

	// #then
	if !result {
		t.Error("expected true for rule file in .cursor/rules")
	}
}

func TestIsRuleFile_NotRuleFile(t *testing.T) {
	// #given
	tempDir := t.TempDir()
	regularFile := filepath.Join(tempDir, "regular.md")
	os.WriteFile(regularFile, []byte("test"), 0644)

	// #when
	result := IsRuleFile(regularFile, tempDir, "/nonexistent")

	// #then
	if result {
		t.Error("expected false for regular file")
	}
}
