package main

import (
	"bytes"
	"errors"
	"fmt"
	"go/ast"
	"go/build"
	"go/doc"
	"go/doc/comment"
	"go/parser"
	"go/printer"
	"go/token"
	"html/template"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// packageAPI is the exported API of one package, in the order that go doc prints it.
type packageAPI struct {
	path    importPath
	name    string
	doc     string
	docHTML template.HTML
	consts  []symbol
	vars    []symbol
	funcs   []symbol
	types   []typeAPI
}

type typeAPI struct {
	symbol
	consts  []symbol
	vars    []symbol
	funcs   []symbol
	methods []symbol
}

// symbolKey names one exported symbol inside its package: "Foo" or, for a method, "Type.Method".
type symbolKey string

type symbolKind string

const (
	kindConst  symbolKind = "const"
	kindVar    symbolKind = "var"
	kindFunc   symbolKind = "func"
	kindType   symbolKind = "type"
	kindMethod symbolKind = "method"
)

// symbol is one declaration. A grouped const or var block is one symbol that declares several names.
type symbol struct {
	key     symbolKey
	names   []symbolKey
	kind    symbolKind
	decl    string
	doc     string
	docHTML template.HTML
}

func loadPackages(mod module, rel string, recursive bool) (map[importPath]packageAPI, error) {
	dirs, err := packageDirs(filepath.Join(mod.dir, rel), recursive)
	if err != nil {
		return nil, err
	}
	packages := make(map[importPath]packageAPI, len(dirs))
	for _, dir := range dirs {
		api, found, err := loadPackage(mod, dir)
		if err != nil {
			return nil, err
		}
		if found {
			packages[api.path] = api
		}
	}
	return packages, nil
}

func packageDirs(root string, recursive bool) ([]string, error) {
	if !recursive {
		return []string{root}, nil
	}
	var dirs []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if errors.Is(err, fs.ErrNotExist) && path == root {
			return fs.SkipAll
		}
		if err != nil {
			return err
		}
		if !entry.IsDir() {
			return nil
		}
		if path != root && isOutsidePackageTree(path) {
			return fs.SkipDir
		}
		dirs = append(dirs, path)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walk packages under %s: %w", root, err)
	}
	return dirs, nil
}

// isOutsidePackageTree reports a dir that the go command skips in "./...", or a nested module.
func isOutsidePackageTree(dir string) bool {
	name := filepath.Base(dir)
	if name == "testdata" || name == "vendor" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
		return true
	}
	return fileExists(filepath.Join(dir, "go.mod"))
}

func loadPackage(mod module, dir string) (packageAPI, bool, error) {
	if !fileExists(dir) {
		return packageAPI{}, false, nil
	}
	buildPkg, err := build.Default.ImportDir(dir, 0)
	var noGo *build.NoGoError
	if errors.As(err, &noGo) {
		return packageAPI{}, false, nil
	}
	if err != nil {
		return packageAPI{}, false, fmt.Errorf("read package in %s: %w", dir, err)
	}

	fset := token.NewFileSet()
	files := make([]*ast.File, 0, len(buildPkg.GoFiles))
	for _, name := range buildPkg.GoFiles {
		file, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, parser.ParseComments)
		if err != nil {
			return packageAPI{}, false, fmt.Errorf("parse %s: %w", filepath.Join(dir, name), err)
		}
		files = append(files, file)
	}
	path := mod.importPathOf(dir)
	pkg, err := doc.NewFromFiles(fset, files, string(path))
	if err != nil {
		return packageAPI{}, false, fmt.Errorf("read doc of %s: %w", path, err)
	}
	return newPackageAPI(mod, fset, pkg), true, nil
}

func newPackageAPI(mod module, fset *token.FileSet, pkg *doc.Package) packageAPI {
	reader := docReader{module: mod.path, fset: fset, pkg: pkg}
	api := packageAPI{
		path:    importPath(pkg.ImportPath),
		name:    pkg.Name,
		doc:     pkg.Doc,
		docHTML: reader.html(pkg.Doc),
		consts:  reader.values(pkg.Consts, kindConst),
		vars:    reader.values(pkg.Vars, kindVar),
		funcs:   reader.funcs(pkg.Funcs),
	}
	for _, t := range pkg.Types {
		api.types = append(api.types, typeAPI{
			symbol:  reader.typeSymbol(t),
			consts:  reader.values(t.Consts, kindConst),
			vars:    reader.values(t.Vars, kindVar),
			funcs:   reader.funcs(t.Funcs),
			methods: reader.methods(t.Name, t.Methods),
		})
	}
	return api
}

// symbols lists every declaration of the package, also the ones grouped under a type.
func (api packageAPI) symbols() []symbol {
	all := slices.Concat(api.consts, api.vars, api.funcs)
	for _, t := range api.types {
		all = slices.Concat(all, []symbol{t.symbol}, t.consts, t.vars, t.funcs, t.methods)
	}
	return all
}

type docReader struct {
	module importPath
	fset   *token.FileSet
	pkg    *doc.Package
}

func (r docReader) values(values []*doc.Value, kind symbolKind) []symbol {
	symbols := make([]symbol, 0, len(values))
	for _, v := range values {
		names := make([]symbolKey, 0, len(v.Names))
		for _, name := range v.Names {
			names = append(names, symbolKey(name))
		}
		if len(names) == 0 {
			continue
		}
		symbols = append(symbols, r.symbol(names, kind, v.Decl, v.Doc))
	}
	return symbols
}

func (r docReader) funcs(funcs []*doc.Func) []symbol {
	symbols := make([]symbol, 0, len(funcs))
	for _, f := range funcs {
		symbols = append(symbols, r.symbol([]symbolKey{symbolKey(f.Name)}, kindFunc, f.Decl, f.Doc))
	}
	return symbols
}

func (r docReader) methods(typeName string, methods []*doc.Func) []symbol {
	symbols := make([]symbol, 0, len(methods))
	for _, m := range methods {
		key := symbolKey(typeName + "." + m.Name)
		symbols = append(symbols, r.symbol([]symbolKey{key}, kindMethod, m.Decl, m.Doc))
	}
	return symbols
}

func (r docReader) typeSymbol(t *doc.Type) symbol {
	return r.symbol([]symbolKey{symbolKey(t.Name)}, kindType, t.Decl, t.Doc)
}

func (r docReader) symbol(names []symbolKey, kind symbolKind, decl ast.Node, docText string) symbol {
	return symbol{
		key:     names[0],
		names:   names,
		kind:    kind,
		decl:    r.print(decl),
		doc:     docText,
		docHTML: r.html(docText),
	}
}

func (r docReader) print(node ast.Node) string {
	var buf bytes.Buffer
	config := printer.Config{Mode: printer.UseSpaces | printer.TabIndent, Tabwidth: 4}
	if err := config.Fprint(&buf, r.fset, node); err != nil {
		return fmt.Sprintf("print declaration: %v", err)
	}
	return buf.String()
}

// html renders a doc comment. A doc link to a package of this module points at its anchor on the page.
func (r docReader) html(text string) template.HTML {
	docPrinter := r.pkg.Printer()
	docPrinter.DocLinkURL = func(link *comment.DocLink) string {
		path := importPath(link.ImportPath)
		if path == "" {
			path = importPath(r.pkg.ImportPath)
		}
		key := symbolKey(link.Name)
		if link.Recv != "" {
			key = symbolKey(link.Recv + "." + link.Name)
		}
		if path != r.module && !strings.HasPrefix(string(path), string(r.module)+"/") {
			return link.DefaultURL("https://pkg.go.dev")
		}
		return "#" + anchorID(path, key)
	}
	return template.HTML(docPrinter.HTML(r.pkg.Parser().Parse(text)))
}

func anchorID(path importPath, key symbolKey) string {
	if key == "" {
		return string(path)
	}
	return string(path) + "." + string(key)
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
