package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/remoterabbit/open-docs/internal/config"
)

func TestResolveOutput(t *testing.T) {
	dir := filepath.Join("mods", "vpc")
	readme := filepath.Join(dir, "README.md")
	cases := []struct {
		name, docsFile, cfgMode, modeFlag, outFlag string
		wantFile, wantMode                         string
	}{
		{name: "nothing set prints", wantFile: readme, wantMode: config.ModeStdout},
		{
			name:     "docsfile alone replaces it",
			docsFile: "DOCS.md",
			wantFile: filepath.Join(dir, "DOCS.md"), wantMode: config.ModeReplace,
		},
		{
			name:     "mode alone targets README.md",
			cfgMode:  config.ModeInject,
			wantFile: readme, wantMode: config.ModeInject,
		},
		{
			name:     "explicit stdout keeps docsfile from writing",
			docsFile: "DOCS.md", cfgMode: config.ModeStdout,
			wantFile: filepath.Join(dir, "DOCS.md"), wantMode: config.ModeStdout,
		},
		{
			name:     "-o is relative to the working directory and replaces",
			docsFile: "DOCS.md", cfgMode: config.ModeInject, outFlag: "out.md",
			wantFile: "out.md", wantMode: config.ModeReplace,
		},
		{
			name:    "-m overrides -o's replace",
			outFlag: "out.md", modeFlag: config.ModeInject,
			wantFile: "out.md", wantMode: config.ModeInject,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Load a real file so the embedded defaults take part, as in a run.
			var hcl strings.Builder
			hcl.WriteString("main {\n")
			if tc.docsFile != "" {
				fmt.Fprintf(&hcl, "  docsfile = %q\n", tc.docsFile)
			}
			if tc.cfgMode != "" {
				fmt.Fprintf(&hcl, "  mode = %q\n", tc.cfgMode)
			}
			hcl.WriteString("}\n")
			path := filepath.Join(t.TempDir(), config.DefaultFilename)
			if err := os.WriteFile(path, []byte(hcl.String()), 0o644); err != nil {
				t.Fatal(err)
			}
			cfg, err := config.Load(path)
			if err != nil {
				t.Fatal(err)
			}

			file, mode := resolveOutput(cfg, dir, tc.modeFlag, tc.outFlag)
			if file != tc.wantFile || mode != tc.wantMode {
				t.Fatalf("resolveOutput = %q, %q; want %q, %q", file, mode, tc.wantFile, tc.wantMode)
			}
		})
	}
}
