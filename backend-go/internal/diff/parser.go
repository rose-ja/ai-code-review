package diff

import (
	"bufio"
	"fmt"
	"io"
	"sort"
	"strings"
)

type FileStat struct {
	Path    string `json:"path"`
	Added   int    `json:"added"`
	Deleted int    `json:"deleted"`
	Binary  bool   `json:"binary,omitempty"`
}

type Stats struct {
	Files        []FileStat `json:"files"`
	TotalAdded   int        `json:"total_added"`
	TotalDeleted int        `json:"total_deleted"`
}

func Parse(r io.Reader) (Stats, error) {
	if r == nil {
		return Stats{}, fmt.Errorf("diff reader is nil")
	}

	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)

	var stats Stats
	var current *FileStat
	inHunk := false

	flush := func() {
		if current == nil {
			return
		}
		if current.Path != "" {
			stats.Files = append(stats.Files, *current)
			stats.TotalAdded += current.Added
			stats.TotalDeleted += current.Deleted
		}
		current = nil
	}

	for scanner.Scan() {
		line := strings.TrimPrefix(scanner.Text(), "\ufeff")

		// 1. 新文件开始
		if strings.HasPrefix(line, "diff --git ") {
			flush()
			inHunk = false
			current = &FileStat{Path: parseGitPath(line)}
			continue
		}
		if current == nil {
			continue
		}

		// 2. 还没进 hunk：只处理路径和 hunk 头
		if !inHunk {
			switch {
			case strings.HasPrefix(line, "+++ "):
				if p := parsePathPrefix(line[4:], "b/"); p != "" {
					current.Path = p
				}
			case strings.HasPrefix(line, "--- "):
				if current.Path == "" {
					if p := parsePathPrefix(line[4:], "a/"); p != "" {
						current.Path = p
					}
				}
			case strings.HasPrefix(line, "rename to "):
				current.Path = strings.TrimSpace(strings.TrimPrefix(line, "rename to "))
			case strings.HasPrefix(line, "Binary files "),
				strings.HasPrefix(line, "GIT binary patch"):
				current.Binary = true
			case strings.HasPrefix(line, "@@"):
				inHunk = true
			}
			continue
		}

		// 3. 已在 hunk：只数 + / -
		if strings.HasPrefix(line, "@@") {
			continue
		}
		switch {
		case strings.HasPrefix(line, "+"):
			current.Added++
		case strings.HasPrefix(line, "-"):
			current.Deleted++
		}
	}

	if err := scanner.Err(); err != nil {
		return Stats{}, fmt.Errorf("scan diff: %w", err)
	}
	flush()
	
	sort.Slice(stats.Files, func(i, j int) bool {
		return stats.Files[i].Path < stats.Files[j].Path
	})
	return stats, nil
}

func parseGitPath(line string) string {
	parts := strings.Fields(line)
	if len(parts) < 4 {
		return ""
	}
	return strings.TrimPrefix(parts[3], "b/")
}

func parsePathPrefix(raw, prefix string) string {
	p := strings.TrimSpace(raw)
	p = strings.TrimPrefix(p, prefix)
	if p == "" || p == "/dev/null" {
		return ""
	}
	return p
}
