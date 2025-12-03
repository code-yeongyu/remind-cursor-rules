package core

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/code-yeongyu/remind-cursor-rules/pkg/models"
)

func GetAlreadyReadRulePaths(transcriptPath string) map[string]bool {
	readPaths := make(map[string]bool)
	if transcriptPath == "" {
		return readPaths
	}

	file, err := os.Open(transcriptPath)
	if err != nil {
		return readPaths
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	buf := make([]byte, 0, 1024*1024)
	scanner.Buffer(buf, 10*1024*1024)

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		var entry models.TranscriptEntry
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			continue
		}

		if entry.Type != "assistant" || entry.Message.Role != "assistant" {
			continue
		}

		for _, block := range entry.Message.Content {
			if block.Type != "tool_use" || block.Name != "Read" {
				continue
			}

			filePath := block.Input.FilePath
			if filePath == "" {
				continue
			}

			if !strings.HasSuffix(filePath, ".md") && !strings.HasSuffix(filePath, ".mdc") {
				continue
			}

			absPath, err := filepath.Abs(filePath)
			if err != nil {
				readPaths[filePath] = true
			} else {
				readPaths[absPath] = true
			}
		}
	}
	return readPaths
}
