package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"github.com/Gornak40/algolymp/ejudge"
	"gopkg.in/yaml.v3"
)

type problem struct {
	Toolchains struct {
		Defaults  map[string]string `yaml:"defaults"`
		Overrides map[string]string `yaml:"overrides"`
	} `yaml:"toolchains"`
}

func readProblem(name string) (*problem, error) {
	data, err := os.ReadFile(name)
	if err != nil {
		return nil, err
	}
	var p problem
	if err := yaml.Unmarshal(data, &p); err != nil {
		return nil, err
	}
	return &p, nil
}

// Polygon pins a runtime version. Ejudge's language registry selects the runtime family.
var profiles = []struct {
	name *regexp.Regexp
	id   int
}{
	{regexp.MustCompile(`^(cpython|python-)3\.[0-9]+$`), 23},
	{regexp.MustCompile(`^pypy(-|[0-9]+\.[0-9]+-python)?3\.[0-9]+$`), 64},
	{regexp.MustCompile(`^(cpython|python-)2\.7$`), 13},
	{regexp.MustCompile(`^pypy(-|[0-9]+\.[0-9]+-python)?2\.7$`), 63},
	{regexp.MustCompile(`^(gnu[0-9]+-[cg]\+\+[0-9]+|cpp-gcc-[0-9]+(-cpp[0-9]+)?)$`), 3},
	{regexp.MustCompile(`^(gnu[0-9]+-c[0-9]+|c-gcc-[0-9]+)$`), 2},
	{regexp.MustCompile(`^clang[0-9]+-c\+\+[0-9]+$`), 52},
	{regexp.MustCompile(`^java-[0-9]+$`), 18},
	{regexp.MustCompile(`^pascal-fpc-[0-9.]+(-objfpc|-delphi)?$`), 1},
	{regexp.MustCompile(`^kotlin-[0-9.]+-jvm[0-9]+$`), 71},
	{regexp.MustCompile(`^go-[0-9.]+$`), 60},
	{regexp.MustCompile(`^rust-[0-9.]+-edition[0-9]+$`), 70},
	{regexp.MustCompile(`^javascript-node[0-9]+$`), 72},
	{regexp.MustCompile(`^typescript-[0-9.]+-node[0-9]+$`), 78},
	{regexp.MustCompile(`^csharp-[0-9]+-dotnet[0-9]+(\.[0-9]+)?$`), 73},
}

var extensions = map[string]int{
	".cpp": 3, ".cc": 3, ".cxx": 3, ".c": 2, ".java": 18, ".pas": 1,
	".py": 23, ".pypy": 64, ".kt": 71, ".go": 60, ".rs": 70, ".cs": 73,
	".js": 72, ".ts": 78,
}

func (p *problem) language(fname string) (int, error) {
	ext := filepath.Ext(fname)
	// Ejudge installs the original solutions/ files in solutions1/.
	profile, found := p.Toolchains.Overrides["solutions/"+filepath.Base(fname)]
	if !found {
		profile, found = p.Toolchains.Defaults[ext]
	}
	if found {
		for _, lang := range profiles {
			if lang.name.MatchString(profile) {
				return lang.id, nil
			}
		}
		return 0, fmt.Errorf("%w: toolchain %q", ejudge.ErrUnknownLanguage, profile)
	}
	// Fall back to the local language registry only when no profile was specified.
	if id, ok := extensions[ext]; ok {
		return id, nil
	}
	return 0, fmt.Errorf("%w: %s", ejudge.ErrUnknownLanguage, ext)
}
