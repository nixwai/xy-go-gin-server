package architecture_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/nixwai/xy-go-gin-server/app/module/menu"
	"github.com/nixwai/xy-go-gin-server/app/module/permission"
)

// TestPermissionCatalogReferencesStayRegistered 验证权限目录引用均指向已注册权限。
func TestPermissionCatalogReferencesStayRegistered(t *testing.T) {
	catalog := make(map[string]struct{})
	for _, definition := range permission.RegisteredDefinitions() {
		if definition.Code == "" {
			t.Fatal("permission definition has an empty code")
		}
		if _, exists := catalog[definition.Code]; exists {
			t.Fatalf("duplicate permission definition: %s", definition.Code)
		}
		catalog[definition.Code] = struct{}{}
	}
	for _, entry := range menu.RegisteredEntries() {
		if entry.PermissionCode == nil {
			continue
		}
		if _, exists := catalog[*entry.PermissionCode]; !exists {
			t.Errorf("menu %s references unregistered permission %s", entry.MenuKey, *entry.PermissionCode)
		}
	}

	pattern := regexp.MustCompile(`^(system|asset|article)\.[a-z0-9_.-]+$`)
	root := repositoryRoot(t)
	err := filepath.WalkDir(filepath.Join(root, "app", "module"), func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		relative, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		relative = filepath.ToSlash(relative)
		if relative == "app/module/permission/registry.go" || relative == "app/module/permission/helpers.go" {
			return nil
		}
		parsed, parseErr := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if parseErr != nil {
			return parseErr
		}
		ast.Inspect(parsed, func(node ast.Node) bool {
			literal, ok := node.(*ast.BasicLit)
			if !ok || literal.Kind != token.STRING {
				return true
			}
			value, unquoteErr := strconv.Unquote(literal.Value)
			if unquoteErr != nil || !pattern.MatchString(value) {
				return true
			}
			if _, exists := catalog[value]; !exists {
				t.Errorf("%s references unregistered permission %q", relative, value)
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
