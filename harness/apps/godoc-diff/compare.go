package main

import (
	"html/template"
	"slices"
)

// changeStatus says how a symbol or a package differs from the base ref.
type changeStatus string

const (
	statusSame       changeStatus = "same"
	statusAdded      changeStatus = "added"
	statusChanged    changeStatus = "changed"
	statusDocChanged changeStatus = "doc"
	statusRemoved    changeStatus = "removed"
)

type pageView struct {
	Module          importPath
	Ref             gitRef
	Commit          string
	Packages        []packageView
	NavTree         navNode
	RemovedPackages []importPath
	Count           changeCount
}

type changeCount struct {
	Added, Changed, Doc, Removed int
}

func (c changeCount) plus(status changeStatus) changeCount {
	switch status {
	case statusAdded:
		c.Added++
	case statusChanged:
		c.Changed++
	case statusDocChanged:
		c.Doc++
	case statusRemoved:
		c.Removed++
	}
	return c
}

type packageView struct {
	ID      string
	Path    importPath
	Name    string
	Status  changeStatus
	DocHTML template.HTML
	Changes []symbolView
	Consts  []symbolView
	Vars    []symbolView
	Funcs   []symbolView
	Types   []typeView
	Removed []symbolView
}

type typeView struct {
	symbolView
	Consts  []symbolView
	Vars    []symbolView
	Funcs   []symbolView
	Methods []symbolView
}

type symbolView struct {
	ID         string
	Key        symbolKey
	Kind       symbolKind
	Status     changeStatus
	AddedNames []symbolKey
	Decl       string
	DeclDiff   []diffLine
	DocHTML    template.HTML
	DocDiff    []diffLine
}

func comparePackages(before, current map[importPath]packageAPI) pageView {
	var page pageView
	for _, path := range sortedPaths(current) {
		pkg := comparePackage(before[path], current[path])
		if _, existed := before[path]; !existed {
			pkg.Status = statusAdded
		}
		page.Packages = append(page.Packages, pkg)
		for _, s := range pkg.Changes {
			page.Count = page.Count.plus(s.Status)
		}
	}
	for _, path := range sortedPaths(before) {
		if _, kept := current[path]; !kept {
			page.RemovedPackages = append(page.RemovedPackages, path)
		}
	}
	return page
}

func comparePackage(before, current packageAPI) packageView {
	beforeIndex := indexByName(before)
	compare := func(symbols []symbol) []symbolView {
		views := make([]symbolView, 0, len(symbols))
		for _, s := range symbols {
			views = append(views, compareSymbol(current.path, s, beforeIndex))
		}
		return views
	}

	pkg := packageView{
		ID:      anchorID(current.path, ""),
		Path:    current.path,
		Name:    current.name,
		DocHTML: current.docHTML,
		Consts:  compare(current.consts),
		Vars:    compare(current.vars),
		Funcs:   compare(current.funcs),
		Removed: removedSymbols(before, current),
	}
	for _, t := range current.types {
		pkg.Types = append(pkg.Types, typeView{
			symbolView: compareSymbol(current.path, t.symbol, beforeIndex),
			Consts:     compare(t.consts),
			Vars:       compare(t.vars),
			Funcs:      compare(t.funcs),
			Methods:    compare(t.methods),
		})
	}
	pkg.Changes = append(changedSymbols(pkg), pkg.Removed...)
	pkg.Status = packageStatus(before, current, pkg.Changes)
	return pkg
}

func compareSymbol(path importPath, s symbol, before map[symbolKey]symbol) symbolView {
	view := symbolView{
		ID:      anchorID(path, s.key),
		Key:     s.key,
		Kind:    s.kind,
		Decl:    s.decl,
		DocHTML: s.docHTML,
	}
	var match symbol
	var matched bool
	for _, name := range s.names {
		b, existed := before[name]
		if !existed {
			view.AddedNames = append(view.AddedNames, name)
			continue
		}
		match, matched = b, true
	}
	switch {
	case !matched:
		view.Status = statusAdded
		view.AddedNames = nil
	case match.decl != s.decl:
		view.Status = statusChanged
		view.DeclDiff = lineDiff(match.decl, s.decl)
	case match.doc != s.doc:
		view.Status = statusDocChanged
	default:
		view.Status = statusSame
	}
	if matched && match.doc != s.doc {
		view.DocDiff = lineDiff(match.doc, s.doc)
	}
	return view
}

func removedSymbols(before, current packageAPI) []symbolView {
	currentIndex := indexByName(current)
	var removed []symbolView
	for _, s := range before.symbols() {
		kept := slices.ContainsFunc(s.names, func(name symbolKey) bool {
			_, ok := currentIndex[name]
			return ok
		})
		if kept {
			continue
		}
		removed = append(removed, symbolView{
			ID:      anchorID(before.path, s.key) + ".removed",
			Key:     s.key,
			Kind:    s.kind,
			Status:  statusRemoved,
			Decl:    s.decl,
			DocHTML: s.docHTML,
		})
	}
	return removed
}

func changedSymbols(pkg packageView) []symbolView {
	all := slices.Concat(pkg.Consts, pkg.Vars, pkg.Funcs)
	for _, t := range pkg.Types {
		all = slices.Concat(all, []symbolView{t.symbolView}, t.Consts, t.Vars, t.Funcs, t.Methods)
	}
	return slices.DeleteFunc(all, func(s symbolView) bool { return s.Status == statusSame })
}

func packageStatus(before, current packageAPI, changes []symbolView) changeStatus {
	if len(changes) > 0 {
		return statusChanged
	}
	if before.doc != current.doc {
		return statusDocChanged
	}
	return statusSame
}

func indexByName(api packageAPI) map[symbolKey]symbol {
	index := map[symbolKey]symbol{}
	for _, s := range api.symbols() {
		for _, name := range s.names {
			index[name] = s
		}
	}
	return index
}

func sortedPaths(packages map[importPath]packageAPI) []importPath {
	paths := make([]importPath, 0, len(packages))
	for path := range packages {
		paths = append(paths, path)
	}
	slices.Sort(paths)
	return paths
}
