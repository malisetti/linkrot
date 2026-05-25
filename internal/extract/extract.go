package extract

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Link is a markdown link occurrence in a file.
type Link struct {
	File string
	Line int
	URL  string
	Text string
	Kind string
}

var (
	reImage   = regexp.MustCompile(`!\[([^\]]*)\]\(([^)]+)\)`)
	reInline  = regexp.MustCompile(`\[([^\]]*)\]\(([^)]+)\)`)
	reRefLink = regexp.MustCompile(`\[([^\]]+)\]\[([^\]]*)\]`)
	reRefDef  = regexp.MustCompile(`^\s*\[([^\]]*)\]:\s*(\S+)`)
)

// WalkDir walks markdown files under root and extracts links.
func WalkDir(root string) ([]Link, error) {
	var links []Link
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		name := d.Name()
		if d.IsDir() {
			if name == ".git" || strings.HasPrefix(name, ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(name, ".") || !strings.HasSuffix(strings.ToLower(name), ".md") {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		fileLinks, err := extractFile(rel, path)
		if err != nil {
			return err
		}
		links = append(links, fileLinks...)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return links, nil
}

func extractFile(rel, path string) ([]Link, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var links []Link
	sc := bufio.NewScanner(f)
	lineNum := 0
	for sc.Scan() {
		lineNum++
		line := sc.Text()

		if m := reRefDef.FindStringSubmatch(line); m != nil {
			links = append(links, Link{
				File: rel,
				Line: lineNum,
				URL:  m[2],
				Text: m[1],
				Kind: "reference",
			})
		}

		for _, m := range reImage.FindAllStringSubmatch(line, -1) {
			links = append(links, Link{
				File: rel,
				Line: lineNum,
				URL:  m[2],
				Text: m[1],
				Kind: "image",
			})
		}

		for _, m := range reInline.FindAllStringSubmatchIndex(line, -1) {
			start := m[0]
			if start > 0 && line[start-1] == '!' {
				continue
			}
			links = append(links, Link{
				File: rel,
				Line: lineNum,
				URL:  line[m[4]:m[5]],
				Text: line[m[2]:m[3]],
				Kind: "inline",
			})
		}

		for _, m := range reRefLink.FindAllStringSubmatchIndex(line, -1) {
			end := m[1]
			if end < len(line) && line[end] == '(' {
				continue
			}
			text := line[m[2]:m[3]]
			ref := line[m[4]:m[5]]
			if ref == "" {
				ref = text
			}
			links = append(links, Link{
				File: rel,
				Line: lineNum,
				URL:  ref,
				Text: text,
				Kind: "reference",
			})
		}
	}
	return links, sc.Err()
}
