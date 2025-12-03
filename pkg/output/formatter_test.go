package output

import (
	"strings"
	"testing"

	"github.com/code-yeongyu/remind-cursor-rules/pkg/models"
)

func TestBuildRulePrompt(t *testing.T) {
	// #given
	rule := models.RuleInfo{
		Path:        "/project/.cursor/rules/test.md",
		MatchReason: "alwaysApply",
	}

	// #when
	result := BuildRulePrompt(rule)

	// #then
	if !strings.Contains(result, "/project/.cursor/rules/test.md") {
		t.Error("expected result to contain rule path")
	}
	if !strings.Contains(result, "alwaysApply") {
		t.Error("expected result to contain match reason")
	}
	if !strings.Contains(result, "READ RULE NOW") {
		t.Error("expected result to contain READ RULE NOW")
	}
}

func TestFormatMessages_SingleRule(t *testing.T) {
	// #given
	rules := []models.RuleInfo{
		{Path: "/project/rule1.md", MatchReason: "alwaysApply"},
	}

	// #when
	result := FormatMessages(rules)

	// #then
	if !strings.Contains(result, "rule1.md") {
		t.Error("expected result to contain rule1.md")
	}
}

func TestFormatMessages_MultipleRules(t *testing.T) {
	// #given
	rules := []models.RuleInfo{
		{Path: "/project/rule1.md", MatchReason: "alwaysApply"},
		{Path: "/project/rule2.md", MatchReason: "glob: *.go"},
	}

	// #when
	result := FormatMessages(rules)

	// #then
	if !strings.Contains(result, "rule1.md") {
		t.Error("expected result to contain rule1.md")
	}
	if !strings.Contains(result, "rule2.md") {
		t.Error("expected result to contain rule2.md")
	}
	if !strings.Contains(result, "\n\n") {
		t.Error("expected rules to be separated by double newline")
	}
}

func TestFormatMessages_EmptyRules(t *testing.T) {
	// #given
	rules := []models.RuleInfo{}

	// #when
	result := FormatMessages(rules)

	// #then
	if result != "" {
		t.Errorf("expected empty string, got '%s'", result)
	}
}
