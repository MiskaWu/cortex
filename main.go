// Command knowledge-bridge searches existing research notes or stages a draft.
// Neither operation modifies the research library.
package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

type Hit struct {
	ID          string `json:"id"`
	File        string `json:"file"`
	Title       string `json:"title"`
	Status      string `json:"status"`
	Verified    string `json:"verified"`
	ReviewBy    string `json:"review_by"`
	NeedsReview bool   `json:"needs_review"`
	Entry       string `json:"entry"`
}

type Source interface {
	Search(query string, today time.Time) ([]Hit, error)
}

type Markdown struct{ ResearchDir string }

var topic = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*\.md$`)
var heading = regexp.MustCompile(`^### (K[0-9]{6}-[0-9]{3})(\s|$)`)

func (m Markdown) Search(query string, today time.Time) ([]Hit, error) {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return nil, errors.New("empty query")
	}
	d, err := os.OpenRoot(m.ResearchDir)
	if err != nil {
		return nil, err
	}
	defer d.Close()
	files, err := fs.ReadDir(d.FS(), ".")
	if err != nil {
		return nil, err
	}
	hits := []Hit{}
	for _, f := range files {
		if !topic.MatchString(f.Name()) || !f.Type().IsRegular() {
			continue
		}
		data, err := d.ReadFile(f.Name())
		if err != nil {
			return nil, err
		}
		note := strings.ReplaceAll(strings.TrimPrefix(string(data), "\ufeff"), "\r\n", "\n")
		header, body, ok := strings.Cut(note, "\n---\n")
		if !ok || !strings.HasPrefix(header, "---\n") {
			continue
		}
		meta := map[string]string{}
		for _, line := range strings.Split(header, "\n") {
			k, v, ok := strings.Cut(line, ":")
			if ok {
				meta[k] = strings.Trim(strings.TrimSpace(v), "\"'")
			}
		}
		_, dueErr := time.Parse(time.DateOnly, meta["review_by"])
		_, verifiedErr := time.Parse(time.DateOnly, meta["verified"])
		stale := dueErr != nil || verifiedErr != nil || meta["review_by"] <= today.Format(time.DateOnly) ||
			(meta["status"] != "初版" && meta["status"] != "已複核")
		inSection := false
		id := ""
		lines := strings.Split(body, "\n")
		start := 0
		for i, line := range append(lines, "## ") {
			if !strings.HasPrefix(line, "## ") && !strings.HasPrefix(line, "### ") {
				continue
			}
			if id != "" {
				entry := strings.TrimSpace(strings.Join(lines[start:i], "\n"))
				scope := meta["title"] + "\n" + entry
				if strings.Contains(strings.ToLower(scope), query) {
					hits = append(hits, Hit{ID: id, File: f.Name(), Title: meta["title"], Status: meta["status"], Verified: meta["verified"], ReviewBy: meta["review_by"], NeedsReview: stale, Entry: entry})
				}
				id = ""
			}
			if strings.HasPrefix(line, "## ") {
				inSection = strings.TrimSpace(line) == "## 結論"
			}
			if match := heading.FindStringSubmatch(line); inSection && match != nil {
				id = match[1]
				start = i
			}
		}
	}
	return hits, nil
}

// Stage verifies the result before reporting success. Never replace existing drafts.
func stage(dir string, r io.Reader) (string, error) {
	const max = 2 << 20
	b, err := io.ReadAll(io.LimitReader(r, max+1))
	if err != nil {
		return "", err
	}
	if len(b) > max || !utf8.Valid(b) || strings.TrimSpace(string(b)) == "" {
		return "", errors.New("expected nonempty UTF-8 draft up to 2 MiB")
	}
	if err = os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	name := fmt.Sprintf("%x.md", sha256.Sum256(b))
	path := filepath.Join(dir, name)
	dst, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err == nil {
		_, err = dst.Write(b)
		if err == nil {
			err = dst.Sync()
		}
		closeErr := dst.Close()
		if err != nil {
			return "", err
		}
		if closeErr != nil {
			return "", closeErr
		}
	} else if !errors.Is(err, fs.ErrExist) {
		return "", err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", errors.New("draft path is not a regular file")
	}
	saved, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	if sha256.Sum256(saved) != sha256.Sum256(b) {
		return "", errors.New("draft verification failed; existing file left unchanged")
	}
	return name, nil
}

func run(args []string, input io.Reader, output io.Writer) error {
	enc := json.NewEncoder(output)
	enc.SetIndent("", "  ")
	switch {
	case len(args) == 3 && args[0] == "search":
		var src Source = Markdown{args[1]}
		hits, err := src.Search(args[2], time.Now())
		if err != nil {
			return err
		}
		return enc.Encode(hits)
	case len(args) == 1 && args[0] == "stage":
		name, err := stage(filepath.Join(".local", "inbox"), input)
		if err != nil {
			return err
		}
		return enc.Encode(map[string]string{"state": "staged", "file": name})
	default:
		return errors.New("usage: knowledge-bridge search <research-dir> <query> | knowledge-bridge stage < draft.md")
	}
}
func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
