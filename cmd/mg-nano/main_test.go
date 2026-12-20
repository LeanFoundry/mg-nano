package main

import (
	"os/exec"
	"path/filepath"
	"regexp"
	"testing"
)

func TestVersionFlag(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "mg-nano")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	out, err := exec.Command(bin, "-version").CombinedOutput()
	if err != nil {
		t.Fatalf("-version: %v\n%s", err, out)
	}
	if !regexp.MustCompile(`^mg-nano (v\d+\.\d+\.\d+\S*|\(devel\))\n$`).Match(out) {
		t.Fatalf("-version printed %q", out)
	}
}
