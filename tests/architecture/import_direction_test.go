package architecture_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

// TestSubpackageImportDirections 验证子包之间的导入方向限制。
func TestSubpackageImportDirections(t *testing.T) {
	root := repositoryRoot(t)
	err := filepath.WalkDir(filepath.Join(root, "app", "module"), func(path string, entry fs.DirEntry, walkErr error) error {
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
		parts := strings.Split(pkg, "/")
		if len(parts) < 4 {
			return nil
		}
		module := parts[2]
		for _, spec := range parsed.Imports {
			importPath := strings.Trim(spec.Path.Value, `"`)
			const modulePrefix = "github.com/nixwai/xy-go-gin-server/"
			if !strings.HasPrefix(importPath, modulePrefix) {
				if parts[3] == "contract" && (importPath == "github.com/gin-gonic/gin" || importPath == "net/http") {
					t.Errorf("%s contract must not depend on an HTTP framework: %s", pkg, importPath)
				}
				continue
			}
			dep := strings.TrimPrefix(importPath, modulePrefix)
			depParts := strings.Split(dep, "/")
			switch parts[3] {
			case "repository":
				if dep == "app/module/"+module || dep == "app/module/"+module+"/service" || dep == "app/module/"+module+"/transport" {
					t.Errorf("%s repository must not import %s", pkg, dep)
				}
			case "contract":
				if strings.HasPrefix(dep, "app/module/") && !strings.HasSuffix(dep, "/dto") && !strings.HasSuffix(dep, "/contract") {
					t.Errorf("%s contract must stay a leaf and cannot import %s", pkg, dep)
				}
			case "transport":
				if strings.Contains(dep, "/repository") || strings.Contains(dep, "/transport") {
					t.Errorf("%s transport must not import storage or another transport: %s", pkg, dep)
				}
				if strings.HasPrefix(dep, "app/module/") && len(depParts) >= 4 && depParts[3] == "service" && depParts[2] != module {
					t.Errorf("%s transport must not import another module service: %s", pkg, dep)
				}
			case "service":
				if dep == "app/module/"+module {
					t.Errorf("%s service must not import its parent module root: %s", pkg, dep)
				}
				if strings.Contains(dep, "/transport") {
					t.Errorf("%s service must not import transport: %s", pkg, dep)
				}
				if strings.HasPrefix(dep, "app/module/") && len(depParts) >= 4 && depParts[2] == module {
					switch depParts[3] {
					case "repository", "processor", "session", "storage", "wechat", "transport":
						t.Errorf("%s service must not import module adapter package %s", pkg, dep)
					}
				}
				if strings.HasPrefix(dep, "app/module/") && len(depParts) >= 4 && depParts[2] != module && (depParts[3] == "repository" || depParts[3] == "service" || depParts[3] == "transport") {
					t.Errorf("%s service must not import another module internal package: %s", pkg, dep)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
