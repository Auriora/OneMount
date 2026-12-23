// Command test-inventory counts top-level Go test signatures in build-selected
// test files. It does not execute TestMain, start a browser or infer test success.
package main

import (
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"io/fs"
	"log"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

func main() {
	ctx := build.Default
	ctx.BuildTags = []string{"webkit41"}
	var files, other, helpers int
	labels := []string{"TestUT_", "TestIT_", "TestSystemST_", "TestST_", "TestProperty"}
	counts := map[string]int{}
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != "." && (strings.HasPrefix(d.Name(), ".") || strings.HasPrefix(d.Name(), "_") || d.Name() == "vendor" || d.Name() == "testdata" || d.Name() == "test-artifacts") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, "_test.go") {
			return nil
		}
		ok, err := ctx.MatchFile(filepath.Dir(path), d.Name())
		if err != nil || !ok {
			return err
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		files++
		for _, decl := range file.Decls {
			f, ok := decl.(*ast.FuncDecl)
			if !ok {
				continue
			}
			n := f.Name.Name
			if !strings.HasPrefix(n, "Test") {
				continue
			}
			r, _ := utf8.DecodeRuneInString(strings.TrimPrefix(n, "Test"))
			if f.Recv != nil || unicode.IsLower(r) || f.Type.Params.NumFields() != 1 || f.Type.Results != nil || f.Type.TypeParams != nil {
				helpers++
				continue
			}
			ptr, ok := f.Type.Params.List[0].Type.(*ast.StarExpr)
			if !ok {
				helpers++
				continue
			}
			var typ string
			switch x := ptr.X.(type) {
			case *ast.SelectorExpr:
				typ = x.Sel.Name
			case *ast.Ident:
				typ = x.Name
			}
			if typ != "T" {
				helpers++
				continue
			}
			matched := false
			for _, label := range labels {
				if strings.HasPrefix(n, label) {
					counts[label]++
					matched = true
					break
				}
			}
			if !matched {
				other++
			}
		}
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("files=%d other_test_names=%d excluded_Test_helpers_or_hooks=%d\n", files, other, helpers)
	for _, label := range labels {
		fmt.Printf("%s %d\n", label, counts[label])
	}
}
