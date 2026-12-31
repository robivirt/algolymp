package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestProblemLanguages(t *testing.T) {
	file := filepath.Join(t.TempDir(), "problem.yaml")
	data := `toolchains:
  defaults:
    .py: pypy3.11
    .cpp: gnu14-g++17
    .cs: csharp-8-dotnet3.1
  overrides:
    solutions/fast_main.py: cpython3.13
    solutions/old_ok.py: pypy-3.11
    solutions/old_main.py: python-3.13
    solutions/new_ok.py: pypy8.0-python3.12
    solutions/unknown.py: custom
    solutions/llvm.cpp: clang18-c++20
`
	if err := os.WriteFile(file, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	p, err := readProblem(file)
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]int{
		"solutions1/fast_main.py": 23, "slow_tl.py": 64,
		"old_ok.py": 64, "old_main.py": 23, "solutions/new_ok.py": 64,
		"reference.cpp": 3, "llvm.cpp": 52, "foo.java": 18, "legacy.cs": 73,
	} {
		if got, err := p.language(name); got != want || err != nil {
			t.Errorf("%s: got %d, %v, want %d", name, got, err, want)
		}
	}
	if _, err := p.language("unknown.py"); err == nil {
		t.Fatal("an unsupported override must not fall back to the .py default")
	}
}
