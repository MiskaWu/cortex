package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// This test exercises the original CLI contract only. A draft receipt is
// not evidence of a working MCP client or a commit to the research library.
func TestHandoffBaseline(t *testing.T) {
	root := t.TempDir()
	research := filepath.Join(root, "research")
	must(t, os.Mkdir(research, 0700))
	input, err := os.ReadFile("testdata/research/example.md")
	must(t, err)
	topic := filepath.Join(research, "example.md")
	must(t, os.WriteFile(topic, input, 0600))
	t.Chdir(root)
	var out bytes.Buffer
	for _, q := range []string{"備份", "K260101-001"} {
		out.Reset()
		must(t, run([]string{"search", research, q}, strings.NewReader(""), &out))
		var hits []Hit
		must(t, json.Unmarshal(out.Bytes(), &hits))
		if len(hits) != 1 || hits[0].ID != "K260101-001" {
			t.Fatalf("search %s returned %v", q, hits)
		}
	}
	draft := "合成研究測試\n僅供驗收"
	for range 2 {
		out.Reset()
		must(t, run([]string{"stage"}, strings.NewReader(draft), &out))
		var receipt struct{ State, File string }
		must(t, json.Unmarshal(out.Bytes(), &receipt))
		want := fmt.Sprintf("%x.md", sha256.Sum256([]byte(draft)))
		if receipt.State != "staged" || receipt.File != want {
			t.Fatalf("bad receipt: %+v", receipt)
		}
		data, err := os.ReadFile(filepath.Join(root, ".local", "inbox", want))
		must(t, err)
		if string(data) != draft {
			t.Fatal("receipt content mismatch")
		}
	}
	files, err := os.ReadDir(filepath.Join(root, ".local", "inbox"))
	must(t, err)
	after, err := os.ReadFile(topic)
	must(t, err)
	if len(files) != 1 || !bytes.Equal(input, after) {
		t.Fatal("unexpected duplicate or research change")
	}
}
