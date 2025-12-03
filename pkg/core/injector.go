package core

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
	"github.com/code-yeongyu/remind-cursor-rules/pkg/models"
	"gopkg.in/yaml.v3"
)

const UserRulesDistancePenalty = 9999

var (
	frontmatterPattern = regexp.MustCompile(`(?s)^---\s*\n(.*?)\n---\s*\n(.*)$`)
	RelevantTools      = map[string]bool{
		"Read": true, "Write": true, "Edit": true, "MultiEdit": true, "NotebookEdit": true,
	}
	skipDirs = map[string]bool{
		".git": true, "node_modules": true, ".venv": true, "__pycache__": true,
		"build": true, "dist": true, ".next": true, ".nuxt": true, "target": true,
		".cache": true, ".pytest_cache": true, ".mypy_cache": true, ".ruff_cache": true,
		"venv": true, "env": true, ".tox": true, ".eggs": true,
	}
	projectMarkers = []string{".git", "pyproject.toml", "package.json", ".venv"}
)

func FindProjectRoot(cwd string) string {
	current := cwd
	home := os.Getenv("HOME")

	for current != filepath.Dir(current) {
		if current == home {
			return cwd
		}
		for _, marker := range projectMarkers {
			if _, err := os.Stat(filepath.Join(current, marker)); err == nil {
				return current
			}
		}
		current = filepath.Dir(current)
	}
	return cwd
}

func shouldSkipDir(name string) bool {
	if skipDirs[name] {
		return true
	}
	if strings.HasSuffix(name, ".egg-info") {
		return true
	}
	return false
}

func findRuleDirs(root string) []string {
	var ruleDirs []string

	var walkDir func(dir string)
	walkDir = func(dir string) {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return
		}

		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}

			name := entry.Name()

			if shouldSkipDir(name) {
				continue
			}
			if strings.HasPrefix(name, ".") && name != ".cursor" && name != ".claude" {
				continue
			}

			entryPath := filepath.Join(dir, name)
			parentName := filepath.Base(dir)

			if (name == "rules" && parentName == ".cursor") || (name == "modular-prompts" && parentName == ".claude") {
				ruleDirs = append(ruleDirs, entryPath)
			}

			walkDir(entryPath)
		}
	}

	walkDir(root)
	return ruleDirs
}

func globRecursive(dir string, extensions []string) []string {
	var results []string

	var walk func(currentDir string)
	walk = func(currentDir string) {
		entries, err := os.ReadDir(currentDir)
		if err != nil {
			return
		}

		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			name := entry.Name()
			for _, ext := range extensions {
				if strings.HasSuffix(name, ext) {
					results = append(results, filepath.Join(currentDir, name))
					break
				}
			}
		}

		for _, entry := range entries {
			if entry.IsDir() {
				walk(filepath.Join(currentDir, entry.Name()))
			}
		}
	}

	walk(dir)
	return results
}

func FindRuleFiles(projectRoot, userRulesDir, currentFilePath string) []models.RuleCandidate {
	var candidates []models.RuleCandidate

	ruleDirs := findRuleDirs(projectRoot)

	for _, ruleDir := range ruleDirs {
		for _, f := range globRecursive(ruleDir, []string{".mdc"}) {
			distance := calculateDistance(f, currentFilePath, projectRoot)
			candidates = append(candidates, models.RuleCandidate{Path: f, Distance: distance})
		}
		for _, f := range globRecursive(ruleDir, []string{".md"}) {
			if strings.HasSuffix(f, ".mdc") {
				continue
			}
			distance := calculateDistance(f, currentFilePath, projectRoot)
			candidates = append(candidates, models.RuleCandidate{Path: f, Distance: distance})
		}
	}

	if info, err := os.Stat(userRulesDir); err == nil && info.IsDir() {
		for _, f := range globRecursive(userRulesDir, []string{".mdc"}) {
			candidates = append(candidates, models.RuleCandidate{Path: f, Distance: UserRulesDistancePenalty})
		}
		for _, f := range globRecursive(userRulesDir, []string{".md"}) {
			if strings.HasSuffix(f, ".mdc") {
				continue
			}
			candidates = append(candidates, models.RuleCandidate{Path: f, Distance: UserRulesDistancePenalty})
		}
	}

	for i := 1; i < len(candidates); i++ {
		for j := i; j > 0 && candidates[j].Distance < candidates[j-1].Distance; j-- {
			candidates[j], candidates[j-1] = candidates[j-1], candidates[j]
		}
	}

	return candidates
}

func calculateDistance(rulePath, currentFile, projectRoot string) int {
	ruleDir := filepath.Dir(rulePath)
	currentDir := filepath.Dir(currentFile)

	ruleRel, err1 := filepath.Rel(projectRoot, ruleDir)
	currentRel, err2 := filepath.Rel(projectRoot, currentDir)
	if err1 != nil || err2 != nil {
		return 9999
	}

	ruleParts := splitPath(ruleRel)
	currentParts := splitPath(currentRel)

	common := 0
	for i := 0; i < len(ruleParts) && i < len(currentParts); i++ {
		if ruleParts[i] == currentParts[i] {
			common++
		} else {
			break
		}
	}
	return len(currentParts) - common
}

func splitPath(path string) []string {
	if path == "." {
		return nil
	}
	return strings.Split(path, string(os.PathSeparator))
}

func ProcessSingleRuleFile(rc models.RuleCandidate, currentFilePath, cwd string, alreadyReadPaths map[string]bool) *models.RuleInfo {
	realPath, err := filepath.Abs(rc.Path)
	if err != nil {
		return nil
	}

	if alreadyReadPaths[realPath] {
		return nil
	}

	content, err := os.ReadFile(rc.Path)
	if err != nil {
		return nil
	}

	metadata := ParseFrontmatter(string(content))
	matchReason := ShouldApply(metadata, currentFilePath, cwd)
	if matchReason == "" {
		return nil
	}

	relPath, err := filepath.Rel(cwd, rc.Path)
	if err != nil || strings.HasPrefix(relPath, "..") {
		relPath = rc.Path
	}

	return &models.RuleInfo{
		Path:         rc.Path,
		RelativePath: relPath,
		Distance:     rc.Distance,
		Content:      string(content),
		Metadata:     metadata,
		MatchReason:  matchReason,
	}
}

func ParseFrontmatter(content string) models.RuleMetadata {
	matches := frontmatterPattern.FindStringSubmatch(content)
	if len(matches) < 2 {
		return models.RuleMetadata{}
	}

	var metadata models.RuleMetadata
	yaml.Unmarshal([]byte(matches[1]), &metadata)
	return metadata
}

func GetGlobs(metadata models.RuleMetadata) []string {
	if metadata.Globs == nil {
		return nil
	}
	switch v := metadata.Globs.(type) {
	case string:
		var globs []string
		for _, g := range strings.Split(v, ",") {
			if trimmed := strings.TrimSpace(g); trimmed != "" {
				globs = append(globs, trimmed)
			}
		}
		return globs
	case []any:
		var globs []string
		for _, item := range v {
			if s, ok := item.(string); ok {
				globs = append(globs, s)
			}
		}
		return globs
	}
	return nil
}

func ShouldApply(metadata models.RuleMetadata, currentFilePath, cwd string) string {
	if metadata.AlwaysApply {
		return "alwaysApply"
	}

	globs := GetGlobs(metadata)
	if len(globs) == 0 {
		return ""
	}

	relPath, err := filepath.Rel(cwd, currentFilePath)
	if err != nil {
		return ""
	}
	fileName := filepath.Base(currentFilePath)

	for _, pattern := range globs {
		if matched, _ := doublestar.Match(pattern, relPath); matched {
			return "glob: " + pattern
		}
		if matched, _ := doublestar.Match(pattern, fileName); matched {
			return "glob: " + pattern + " (filename match)"
		}
	}
	return ""
}

func SortRules(rules []models.RuleInfo) {
	sort.SliceStable(rules, func(i, j int) bool {
		if rules[i].MatchReason == "alwaysApply" && rules[j].MatchReason != "alwaysApply" {
			return true
		}
		if rules[i].MatchReason != "alwaysApply" && rules[j].MatchReason == "alwaysApply" {
			return false
		}
		iGlobs := len(GetGlobs(rules[i].Metadata))
		jGlobs := len(GetGlobs(rules[j].Metadata))
		return iGlobs < jGlobs
	})
}

func IsRuleFile(filePath string, cwd, userRulesDir string) bool {
	if !strings.HasSuffix(filePath, ".md") && !strings.HasSuffix(filePath, ".mdc") {
		return false
	}

	ruleDirs := []string{
		filepath.Join(cwd, ".cursor", "rules"),
		filepath.Join(cwd, ".claude", "modular-prompts"),
		userRulesDir,
	}

	for _, ruleDir := range ruleDirs {
		if _, err := os.Stat(ruleDir); err != nil {
			continue
		}
		if rel, err := filepath.Rel(ruleDir, filePath); err == nil && !strings.HasPrefix(rel, "..") {
			return true
		}
	}
	return false
}
