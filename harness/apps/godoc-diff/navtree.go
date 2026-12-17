package main

import (
	"slices"
	"strings"
)

// navNode is one folder of the module in the sidebar. A folder that holds a package links to it.
type navNode struct {
	Name     string
	ID       string
	Status   changeStatus
	Children []navNode
}

// HasChanges reports a folder whose package, or a package below it, differs from the base ref.
func (n navNode) HasChanges() bool {
	if n.Status != "" && n.Status != statusSame {
		return true
	}
	return slices.ContainsFunc(n.Children, navNode.HasChanges)
}

func buildNavTree(module importPath, packages []packageView) navNode {
	root := navNode{Name: string(module)}
	for _, pkg := range packages {
		rel := strings.TrimPrefix(strings.TrimPrefix(string(pkg.Path), string(module)), "/")
		var folders []string
		if rel != "" {
			folders = strings.Split(rel, "/")
		}
		root = root.withPackage(folders, pkg)
	}
	return root
}

func (n navNode) withPackage(folders []string, pkg packageView) navNode {
	if len(folders) == 0 {
		n.ID = pkg.ID
		n.Status = pkg.Status
		return n
	}
	n.Children = slices.Clone(n.Children)
	i := slices.IndexFunc(n.Children, func(child navNode) bool { return child.Name == folders[0] })
	if i < 0 {
		n.Children = append(n.Children, navNode{Name: folders[0]})
		i = len(n.Children) - 1
	}
	n.Children[i] = n.Children[i].withPackage(folders[1:], pkg)
	return n
}
