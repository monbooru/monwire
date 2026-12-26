package monwire

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const module = "github.com/monbooru/monwire"

func TestImportsStayInsideTheRules(t *testing.T) {
	err := filepath.WalkDir(".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && p != "." && (d.Name() == "testdata" || strings.HasPrefix(d.Name(), ".")) {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(p, ".go") {
			return nil
		}
		f, err := parser.ParseFile(token.NewFileSet(), p, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		dir := path.Dir(filepath.ToSlash(p))
		test := strings.HasSuffix(p, "_test.go")
		for _, spec := range f.Imports {
			imp, _ := strconv.Unquote(spec.Path.Value)
			if why := refused(dir, imp, test); why != "" {
				t.Errorf("%s imports %s: %s", p, imp, why)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func refused(dir, imp string, test bool) string {
	switch {
	case !strings.Contains(strings.Split(imp, "/")[0], "."):
		return ""
	case imp == "github.com/BurntSushi/toml":
		if dir == "." && !test {
			return "the root package imports the standard library only"
		}
		return ""
	case imp != module && !strings.HasPrefix(imp, module+"/"):
		return "monwire imports the standard library and the TOML reader only"
	case test:
		return ""
	case dir == ".":
		return "the root package imports nothing of the module"
	case imp == module:
		return ""
	case path.Dir(dir) == strings.TrimPrefix(imp, module+"/"):
		return ""
	case dir == "install" && imp == module+"/worker":
		return ""
	}
	return "a package imports the root package and its parent, no other"
}
