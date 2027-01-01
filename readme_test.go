package tutorial

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"testing"
)

var textBlock = regexp.MustCompile("(?s)```text\n(.*?)```")

// TestReadmeOutput runs every step and checks that its stdout matches the
// expected output (the last ```text block) in that step's README.md.
func TestReadmeOutput(t *testing.T) {
	dirs, err := filepath.Glob("[0-9][0-9]-*")
	if err != nil {
		t.Fatal(err)
	}
	if len(dirs) == 0 {
		t.Fatal("no step directories found")
	}

	for _, dir := range dirs {
		dir := dir
		t.Run(dir, func(t *testing.T) {
			readme, err := os.ReadFile(filepath.Join(dir, "README.md"))
			if err != nil {
				t.Fatal(err)
			}
			blocks := textBlock.FindAllStringSubmatch(string(readme), -1)
			if len(blocks) == 0 {
				t.Fatalf("%s/README.md has no expected-output text block", dir)
			}
			want := blocks[len(blocks)-1][1]

			cmd := exec.Command("go", "run", "./"+dir)
			out, err := cmd.Output()
			if err != nil {
				if exitErr, ok := err.(*exec.ExitError); ok {
					t.Fatalf("go run ./%s failed: %v\n%s", dir, err, exitErr.Stderr)
				}
				t.Fatalf("go run ./%s failed: %v", dir, err)
			}
			if got := string(out); got != want {
				t.Errorf("output does not match %s/README.md:\n--- got ---\n%s--- want ---\n%s", dir, got, want)
			}
		})
	}
}
