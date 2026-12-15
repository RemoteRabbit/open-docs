package render

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/remoterabbit/open-docs/internal/config"
	"github.com/remoterabbit/open-inspector/pkg/model"
)

func TestDiagnosticsRowStaysOneTableRow(t *testing.T) {
	var b strings.Builder
	renderDiagnostics(&b, config.Default().Diagnostics, []model.Diagnostic{{
		Summary: "Unsupported operator",
		Detail:  "Bitwise operators are not supported.\nDid you mean boolean OR (\"||\")?",
	}}, func(model.Position) string { return "" })

	want := `| Unsupported operator | Bitwise operators are not supported. Did you mean boolean OR ("\|\|")? | - | - |`
	if !strings.Contains(b.String(), want+"\n") {
		t.Fatalf("diagnostics table:\n%s\nwant row:\n%s", b.String(), want)
	}
}

func TestPositionLinksRelativeToOutputDocument(t *testing.T) {
	repo := t.TempDir()
	moduleDir := filepath.Join(repo, "examples", "vpc")
	p := model.Position{
		Filename: filepath.ToSlash(filepath.Join(moduleDir, "main file.tf")),
		Start:    model.Pos{Line: 4, Column: 5, Byte: 69},
		End:      model.Pos{Line: 7, Column: 6, Byte: 139},
	}

	got := position(Position{p, moduleDir, true})
	want := "[`./main file.tf`](./main%20file.tf#L4-L7) [4:5:69 -> 7:6:139]"
	if got != want {
		t.Fatalf("position() = %q, want %q", got, want)
	}

	got = position(Position{p, repo, true})
	want = "[`./examples/vpc/main file.tf`](./examples/vpc/main%20file.tf#L4-L7) [4:5:69 -> 7:6:139]"
	if got != want {
		t.Fatalf("position() = %q, want %q", got, want)
	}

	got = position(Position{p, repo, false})
	want = "[`./examples/vpc/main file.tf`](./examples/vpc/main%20file.tf#L4-L7)"
	if got != want {
		t.Fatalf("position() = %q, want %q", got, want)
	}

	p.End.Line = p.Start.Line
	got = position(Position{p, moduleDir, true})
	want = "[`./main file.tf`](./main%20file.tf#L4) [4:5:69 -> 4:6:139]"
	if got != want {
		t.Fatalf("position() = %q, want %q", got, want)
	}
}
