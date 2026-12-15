//go:build skillcheck

package mcpserver

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/JC-SYSU/pubmed-surfing/internal/pubmed"
)

// Exercise the SDK's real input validation without sending example queries to NCBI.
type offlineTransport struct{}

func (offlineTransport) Do(*http.Request) (*http.Response, error) {
	return nil, context.DeadlineExceeded
}

func TestSkillExamples(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	ct, st := mcp.NewInMemoryTransports()
	service := pubmed.NewService(pubmed.Options{
		HTTP:  pubmed.NewHTTPClient(offlineTransport{}, nil),
		Sleep: func(context.Context, time.Duration) error { return nil },
	})
	ss, err := New(service).Connect(ctx, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ss.Close()
	client := mcp.NewClient(&mcp.Implementation{Name: "skill-check", Version: "1"}, nil)
	cs, err := client.Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()
	list, err := cs.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	tools := map[string]bool{}
	for _, tool := range list.Tools {
		tools[tool.Name] = false
	}

	root := filepath.Join("..", "..")
	skill := filepath.Join(root, "skills", "pubmed-surfing")
	entry := filepath.Join(skill, "SKILL.md")
	refs, err := filepath.Glob(filepath.Join(skill, "references", "*.md"))
	if err != nil || len(refs) == 0 {
		t.Fatalf("skill references: %v %v", refs, err)
	}
	files := append([]string{entry}, refs...)
	read := func(path string) string {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return strings.ReplaceAll(string(b), "\r\n", "\n")
	}
	body := read(entry)
	for _, ref := range refs {
		if !strings.Contains(body, "(references/"+filepath.Base(ref)+")") {
			t.Errorf("unlinked guide: %s", ref)
		}
	}
	for _, link := range regexp.MustCompile(`\]\((references/[^)]+)\)`).FindAllStringSubmatch(body, -1) {
		read(filepath.Join(skill, link[1]))
	}

	// Each JSON fence belongs to the last tool named in an inline code span.
	token := regexp.MustCompile("`(pubmed_[a-z_]+)`|```json\\n([\\s\\S]*?)\\n```")
	var estimate string
	checkedPair := false
	for _, path := range append(files, filepath.Join(root, "USAGE.md")) {
		name := ""
		doc := read(path)
		fences := strings.Count(doc, "```json")
		for _, match := range token.FindAllStringSubmatch(doc, -1) {
			if match[1] != "" {
				name = match[1]
				if _, ok := tools[name]; !ok {
					t.Fatalf("%s: unknown tool %s", path, name)
				}
				if filepath.Dir(path) != root {
					tools[name] = true
				}
				continue
			}
			fences--
			var args map[string]any
			if err := json.Unmarshal([]byte(match[2]), &args); err != nil {
				t.Fatalf("%s: %v", path, err)
			}
			if filepath.Base(path) == "search.md" {
				switch name {
				case "pubmed_get_total_count":
					estimate, _ = args["query"].(string)
				case "pubmed_search":
					if estimate == "" || args["query"] != estimate || args["retmax"] != float64(250) || args["confirm_full"] != true {
						t.Fatalf("expected the counted query and confirmed 250-record example: %v", args)
					}
					checkedPair = true
				}
			}
			t.Run(filepath.Base(path)+"/"+name, func(t *testing.T) {
				res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
				if err != nil || res.IsError {
					t.Fatalf("MCP rejected %s: %v %+v", match[2], err, res)
				}
				// Service errors are expected for network calls. Formatting supplied records is offline.
				if name == "pubmed_format_citations" && args["papers"] != nil {
					out := res.StructuredContent.(map[string]any)
					if out["count"] != float64(1) || len(out["errors"].([]any)) != 0 || !strings.Contains(out["formatted"].(string), "Offline example") {
						t.Fatal(out)
					}
				}
			})
		}
		if fences != 0 {
			t.Errorf("%s: unparsed JSON example", path)
		}
	}
	if !checkedPair {
		t.Error("missing count and confirmed search examples")
	}
	for name, mentioned := range tools {
		if !mentioned {
			t.Errorf("skill omits %s", name)
		}
	}
}
