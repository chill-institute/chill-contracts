package workflowpolicy

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestReleaseCandidate(t *testing.T) {
	for _, tc := range []struct {
		name, version, prefix, imported, want string
	}{
		{"patch", "3.8.2", "v3", "v3", ""},
		{"wrong major", "4.0.0", "v3", "v3", "requires module"},
		{"wrong generator", "3.8.2", "v4", "v3", "go_package_prefix"},
		{"wrong import", "3.8.2", "v3", "v4", "generated import"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			for _, file := range []string{"package.json", "go.mod", "go.sum", "tools/check-release/main.go"} {
				data, err := os.ReadFile(filepath.Join("../..", file))
				if err != nil {
					t.Fatal(err)
				}
				contents := string(data)
				if file == "go.mod" {
					_, deps, _ := strings.Cut(contents, "\n")
					contents = "module github.com/chill-institute/chill-contracts/v3\n" + deps
				}
				writeFixture(t, dir, file, contents)
			}
			const repo = "github.com/chill-institute/chill-contracts/"
			writeFixture(t, dir, "buf.gen.yaml", "managed:\n  override:\n    - file_option: go_package_prefix\n      value: "+repo+tc.prefix+"/gen/go\n")
			writeFixture(t, dir, "gen/go/connect/client.go", "package connect\nimport _ \""+repo+tc.imported+"/gen/go/api\"\n")
			writeFixture(t, dir, "gen/go/api/api.go", "package api\n")
			cmd := exec.CommandContext(t.Context(), "npm", "version", tc.version, "--no-git-tag-version", "--allow-same-version", "--offline")
			cmd.Dir = dir
			out, err := cmd.CombinedOutput()
			if tc.want == "" && err != nil {
				t.Fatalf("version: %v: %s", err, out)
			}
			if tc.want != "" && (err == nil || !strings.Contains(string(out), tc.want)) {
				t.Fatalf("expected %q, got %v: %s", tc.want, err, out)
			}
		})
	}
}

func writeFixture(t *testing.T, dir, name, contents string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}
}
