package main

import (
	_ "embed"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
)

//go:embed page.html.tmpl
var pageTemplateText string

var pageTemplate = template.Must(template.New("page").Funcs(template.FuncMap{"anchorLink": anchorLink}).Parse(pageTemplateText))

// anchorLink links to an id on the page. html/template would escape the "/" of an import path in a plain href.
// An id is an import path and Go identifiers, which hold no character that is unsafe in a URL.
func anchorLink(id string) template.URL {
	return template.URL("#" + id)
}

func writePage(path string, page pageView) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create dir for page %s: %w", path, err)
	}
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create page %s: %w", path, err)
	}
	if err := pageTemplate.Execute(file, page); err != nil {
		file.Close()
		return fmt.Errorf("render page %s: %w", path, err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("write page %s: %w", path, err)
	}
	return nil
}
