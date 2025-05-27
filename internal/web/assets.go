package web

import (
	"embed"
	"io/fs"
)

//go:embed static
var assets embed.FS

func subdir(path string) fs.FS {
	sub, err := fs.Sub(assets, path)
	if err != nil {
		panic(err)
	}
	return sub
}

func Images() fs.FS  { return subdir("static/images") }
func Static() fs.FS  { return subdir("static") }
func Scripts() fs.FS { return subdir("static/js") }
