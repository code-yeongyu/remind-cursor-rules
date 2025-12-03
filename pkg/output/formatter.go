package output

import (
	"fmt"
	"strings"

	"github.com/code-yeongyu/remind-cursor-rules/pkg/models"
)

func BuildRulePrompt(rule models.RuleInfo) string {
	warning := "This is the most critical problem you're facing right now. " +
		fmt.Sprintf("READ THE RULE FILE '%s' NOW. ", rule.Path) +
		"Tell the user what you were originally trying to do, " +
		"then read the rule and proceed with the rest. " +
		"This rule provides essential context for this codebase. " +
		"Whether you're architecting, reading, exploring, writing, or searching, " +
		"this is something you must do without compromise right now. " +
		"After reading, tell the user what you were doing and continue." +
		"IMMEDIATELY READ THE RULE NOW."
	return fmt.Sprintf("READ RULE NOW: %s (%s)\n%s", rule.Path, rule.MatchReason, warning)
}

func FormatMessages(rules []models.RuleInfo) string {
	var messages []string
	for _, rule := range rules {
		messages = append(messages, BuildRulePrompt(rule))
	}
	return strings.Join(messages, "\n\n")
}
