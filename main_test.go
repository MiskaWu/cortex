package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func TestSearchAndReview(t *testing.T) {
	for _, c := range []struct {
		q, day string
		n      int
		due    bool
	}{
		{"備份", "2026-06-30", 1, false},
		{"k260101-001", "2026-07-01", 1, true},
		{"SHA-256", "2026-07-02", 1, true},
		{"建立範例", "2026-07-02", 0, false},
	} {
		t.Run(c.q, func(t *testing.T) {
			day, err := time.Parse(time.DateOnly, c.day)
			must(t, err)
			hits, err := (Markdown{"testdata/research"}).Search(c.q, day)
			must(t, err)
			if len(hits) != c.n {
				t.Fatal(hits)
			}
			if c.n > 0 && (hits[0].NeedsReview != c.due || hits[0].ID != "K260101-001" || !strings.Contains(hits[0].Entry, "怎麼重驗")) {
				t.Fatal(hits)
			}
		})
	}
}

func TestScopeAndFormat(t *testing.T) {
	dir := t.TempDir()
	sample, err := os.ReadFile("testdata/research/example.md")
	must(t, err)
	must(t, os.Mkdir(filepath.Join(dir, "raw"), 0700))
	for _, p := range []string{"README.md", "_template.md", "raw/report.md"} {
		must(t, os.WriteFile(filepath.Join(dir, p), sample, 0600))
	}
	s := strings.ReplaceAll(string(sample), "2026-07-01", "invalid")
	s = strings.ReplaceAll(s, "## 變更紀錄", "### K260101-002 分隔測試\n\n## 變更紀錄")
	must(t, os.WriteFile(filepath.Join(dir, "example.md"), []byte(strings.ReplaceAll(s, "\n", "\r\n")), 0600))
	src := Markdown{dir}
	hits, err := src.Search("備份", time.Time{})
	must(t, err)
	if len(hits) != 1 || !hits[0].NeedsReview || strings.Contains(hits[0].Entry, "分隔測試") {
		t.Fatal(hits)
	}
	if _, err := src.Search(" ", time.Now()); err == nil {
		t.Fatal("blank query accepted")
	}
}

func TestStageRetryAndConflict(t *testing.T) {
	dir := t.TempDir()
	save := func() (string, error) { return stage(dir, strings.NewReader("測試草稿")) }
	name, err := save()
	must(t, err)
	second, err := save()
	must(t, err)
	entries, err := os.ReadDir(dir)
	must(t, err)
	if len(entries) != 1 || name != second {
		t.Fatal(entries)
	}
	path := filepath.Join(dir, name)
	must(t, os.WriteFile(path, []byte("保留"), 0600))
	if _, err = save(); err == nil {
		t.Fatal("conflict undetected")
	}
	b, err := os.ReadFile(path)
	must(t, err)
	if string(b) != "保留" {
		t.Fatal("overwritten")
	}
}

func TestRejectBadDraft(t *testing.T) {
	dir := t.TempDir()
	for _, s := range []string{"  ", "\xff", strings.Repeat("x", (2<<20)+1)} {
		if _, err := stage(dir, strings.NewReader(s)); err == nil {
			t.Fatal("invalid draft accepted")
		}
	}
	entries, err := os.ReadDir(dir)
	must(t, err)
	if len(entries) != 0 {
		t.Fatal(entries)
	}
}
