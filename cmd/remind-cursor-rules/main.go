package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/code-yeongyu/remind-cursor-rules/pkg/core"
	"github.com/code-yeongyu/remind-cursor-rules/pkg/models"
	"github.com/code-yeongyu/remind-cursor-rules/pkg/output"
)

const hookName = "remind-cursor-rules"

var version = "dev"

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--version" {
		fmt.Println(version)
		os.Exit(0)
	}

	fmt.Fprintf(os.Stderr, "\n[%s]\n", hookName)

	input, err := io.ReadAll(os.Stdin)
	if err != nil || len(input) == 0 {
		fmt.Fprintf(os.Stderr, "[%s] Skipping: No input provided\n", hookName)
		os.Exit(0)
	}

	var data models.PostToolUseInput
	if err := json.Unmarshal(input, &data); err != nil {
		fmt.Fprintf(os.Stderr, "[%s] Skipping: Invalid input format\n", hookName)
		os.Exit(0)
	}

	if !core.RelevantTools[data.ToolName] {
		fmt.Fprintf(os.Stderr, "[%s] Skipping: Tool %s not relevant\n", hookName, data.ToolName)
		os.Exit(0)
	}

	filePath := data.ToolInput.GetFilePath()
	if filePath == "" {
		fmt.Fprintf(os.Stderr, "[%s] Skipping: No file path provided\n", hookName)
		os.Exit(0)
	}

	currentFilePath, _ := filepath.Abs(filePath)

	selfPath, _ := filepath.Abs(os.Args[0])
	if currentFilePath == selfPath {
		fmt.Fprintf(os.Stderr, "[%s] Skipping: Self-reference detected\n", hookName)
		os.Exit(0)
	}

	cwd := data.Cwd
	if cwd == "" {
		cwd, _ = os.Getwd()
	}

	projectRoot := core.FindProjectRoot(cwd)
	userRulesDir := filepath.Join(os.Getenv("HOME"), ".claude", "modular-prompts")

	if data.ToolName == "Read" && core.IsRuleFile(currentFilePath, cwd, userRulesDir) {
		fmt.Fprintf(os.Stderr, "[%s] Success: Rule file read\n", hookName)
		os.Exit(0)
	}

	ruleCandidates := core.FindRuleFiles(projectRoot, userRulesDir, currentFilePath)

	if len(ruleCandidates) == 0 {
		fmt.Fprintf(os.Stderr, "[%s] Success: No rule files found\n", hookName)
		os.Exit(0)
	}

	alreadyReadPaths := core.GetAlreadyReadRulePaths(data.TranscriptPath)

	var rulesToInject []models.RuleInfo
	for _, rc := range ruleCandidates {
		rule := core.ProcessSingleRuleFile(rc, currentFilePath, cwd, alreadyReadPaths)
		if rule != nil {
			rulesToInject = append(rulesToInject, *rule)
		}
	}

	core.SortRules(rulesToInject)

	if len(rulesToInject) == 0 {
		fmt.Fprintf(os.Stderr, "[%s] Success: All rules already in context\n", hookName)
		os.Exit(0)
	}

	fmt.Fprintln(os.Stderr, output.FormatMessages(rulesToInject))
	os.Exit(2)
}
