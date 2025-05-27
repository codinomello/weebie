package web

import (
	"io/fs"
	"testing"
)

func TestEmbeddedAssets(t *testing.T) {
	for _, tc := range []struct {
		files fs.FS
		path  string
	}{
		{Images(), "icons/house_with_garden.png"},
		{Static(), "css/global.css"},
		{Scripts(), "script.js"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			if _, err := fs.Stat(tc.files, tc.path); err != nil {
				t.Fatal(err)
			}
		})
	}
}
