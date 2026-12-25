// Package assets collects all static pandoc templates, configs, filters, and static inclusions.
package assets

import (
	"embed"
	"io/fs"
)

//go:embed templates/* filters/* web/* portable/*
var Content embed.FS

// WebRoot returns the filesystem subtree for dist root files (index.html, favicons).
func WebRoot() (fs.FS, error) {
	return fs.Sub(Content, "web/root")
}

// WebStatic returns the filesystem subtree for /assets/ (css, js, katex, fonts).
func WebStatic() (fs.FS, error) {
	return fs.Sub(Content, "web/static")
}

// PortableScript reads an embedded portable launcher script by name.
func PortableScript(name string) ([]byte, error) {
	return Content.ReadFile("portable/" + name)
}
