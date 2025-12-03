# remind-cursor-rules

[![Go Report Card](https://goreportcard.com/badge/github.com/code-yeongyu/remind-cursor-rules)](https://goreportcard.com/report/github.com/code-yeongyu/remind-cursor-rules)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

A Claude Code post-tool-use hook that automatically injects contextual coding rules. It bridges the gap between Cursor's `.cursorrules` and Claude Code, ensuring project-specific standards are applied dynamically based on the files being accessed.

## Overview

`remind-cursor-rules` operates as a hook within the Claude Code environment. When Claude uses tools to read, write, or edit files, this utility activates to scan for relevant rule files. It matches these rules against the current context using glob patterns and injects them into the session, ensuring consistency and adherence to project standards without manual prompting.

## Features

- **Automatic Context Injection**: Triggers on file operations to provide relevant context immediately.
- **Dual Format Support**: Supports both Cursor rules (`.cursor/rules/*.mdc`) and Modular Prompts (`.claude/modular-prompts/*.md`).
- **Flexible Matching**: Uses YAML frontmatter to apply rules globally (`alwaysApply: true`) or based on specific file patterns (`globs`).
- **Pure Go**: Lightweight, fast execution with no CGO dependencies.
- **Zero Config Integration**: Designed to work seamlessly with standard Claude Code hook configurations.

## Installation

### Homebrew (macOS)

```bash
brew tap code-yeongyu/tap
brew install remind-cursor-rules
```

### Go Install

```bash
go install github.com/code-yeongyu/remind-cursor-rules/cmd/remind-cursor-rules@latest
```

### Manual Installation

Download the latest binary for your platform from the [GitHub Releases](https://github.com/code-yeongyu/remind-cursor-rules/releases) page.

## Configuration

To enable the hook, add the following configuration to your Claude Code settings file located at `~/.claude/settings.json`.

```json
{
  "hooks": {
    "post-tool-use": [
      {
        "matcher": "Read|Write|Edit|MultiEdit|NotebookEdit",
        "hooks": [
          {
            "type": "command",
            "command": "remind-cursor-rules"
          }
        ]
      }
    ]
  }
}
```

This configuration ensures `remind-cursor-rules` runs after any file modification or reading operation.

## Defining Rules

Rules are defined in markdown files with YAML frontmatter. Place your rule files in one of the following directories:
- `.cursor/rules/` (extension `.mdc`)
- `.claude/modular-prompts/` (extension `.md`)

### Format Specification

Each rule file must begin with a YAML frontmatter block defining its scope.

**Parameters:**
- `description`: A brief summary of the rule's purpose.
- `alwaysApply`: (Boolean) If `true`, the rule is injected regardless of the file context.
- `globs`: (List of Strings) Glob patterns matching the files that should trigger this rule.

### Example: Python Coding Standards

Create a file at `.cursor/rules/python-standards.mdc`:

```yaml
---
description: Enforce Python type hinting and docstring standards
globs:
  - "*.py"
  - "src/**/*.py"
---

# Python Coding Standards

1. All functions must have type hints.
2. Use Google-style docstrings.
3. Sort imports using isort.
```

## Hook Protocol

`remind-cursor-rules` adheres to the Claude Code hook protocol:

1. **Input**: Receives tool use results and environment context via `stdin` in JSON format.
2. **Processing**: matches accessed files against the glob patterns defined in rule files.
3. **Output**:
   - **Suggestions**: Injected context is sent to `stderr` formatted for Claude to read.
   - **Exit Code**: Returns `0` on success or `2` to indicate a hard failure (though it typically fails soft to avoid disrupting the user session).

## License

This project is licensed under the MIT License. See the [LICENSE](LICENSE) file for details.
