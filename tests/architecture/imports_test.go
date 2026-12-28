package architecture_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const modulePath = "github.com/nixwai/xy-go-gin-server"

// TestApplicationImportBoundaries 验证应用包允许的导入边界。
func TestApplicationImportBoundaries(t *testing.T) {
	root := repositoryRoot(t)
	graph := make(map[string]map[string]struct{})
	err := filepath.WalkDir(filepath.Join(root, "app"), func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		parsed, parseErr := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if parseErr != nil {
			return parseErr
		}
		relative, relErr := filepath.Rel(root, filepath.Dir(path))
		if relErr != nil {
			return relErr
		}
		pkg := filepath.ToSlash(relative)
		if graph[pkg] == nil {
			graph[pkg] = make(map[string]struct{})
		}
		for _, spec := range parsed.Imports {
			importPath := strings.Trim(spec.Path.Value, `"`)
			if strings.HasPrefix(importPath, modulePath+"/app/") {
				graph[pkg][strings.TrimPrefix(importPath, modulePath+"/")] = struct{}{}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	for pkg, deps := range graph {
		for dep := range deps {
			if pkg == "app/router" && strings.HasPrefix(dep, "app/module/") {
				t.Errorf("router must not import business module %s", dep)
			}
			if strings.HasPrefix(pkg, "app/module/") && (dep == "app/bootstrap" || dep == "app/router") {
				t.Errorf("%s must not import %s", pkg, dep)
			}
			if strings.HasPrefix(pkg, "app/module/") && strings.HasSuffix(pkg, "/repository") {
				parts := strings.Split(pkg, "/")
				if len(parts) >= 4 {
					moduleRoot := strings.Join(parts[:4], "/")
					if dep == moduleRoot {
						t.Errorf("%s must not import parent module root %s", pkg, dep)
					}
				}
			}
			if pkg == "app/model" && strings.HasPrefix(dep, "app/") {
				t.Errorf("app/model must not import %s", dep)
			}
			if pkg == "app/bootstrap" && dep == "app/router" {
				t.Errorf("app/bootstrap must not import app/router")
			}
		}
	}

	visit := make(map[string]int)
	var stack []string
	var visitPackage func(string)
	visitPackage = func(pkg string) {
		visit[pkg] = 1
		stack = append(stack, pkg)
		for dep := range graph[pkg] {
			if visit[dep] == 1 {
				cycleStart := 0
				for index, item := range stack {
					if item == dep {
						cycleStart = index
						break
					}
				}
				t.Errorf("application package cycle: %s", strings.Join(append(append([]string{}, stack[cycleStart:]...), dep), " -> "))
				continue
			}
			if visit[dep] == 0 {
				visitPackage(dep)
			}
		}
		stack = stack[:len(stack)-1]
		visit[pkg] = 2
	}
	for pkg := range graph {
		if visit[pkg] == 0 {
			visitPackage(pkg)
		}
	}
}

func repositoryRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, statErr := os.Stat(filepath.Join(dir, "go.mod")); statErr == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}
