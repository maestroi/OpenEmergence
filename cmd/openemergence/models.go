package main

import (
	"fmt"
	"hash/fnv"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"openemergence"
)

// The 3D view's models are a folder beside the server, not part of the binary:
// tools/pack-3d-models.py makes it, docs/GAME-UI.md says how a server gets it.

// modelFiles are the ones without which the village is not to be recognised: a
// body of each kind, their movements and a thing of the village.
var modelFiles = []string{
	"Ultimate Modular Men- Feb 2022/Individual Characters/glTF/Casual_2.gltf",
	"Ultimate Modular Women - April 2022/Individual Characters/glTF/Casual.gltf",
	"Universal Animation Library 2[Standard]/Unreal-Godot/UAL2_Standard.glb",
	"Ultimate Fantasy RTS - Aug 2022/glTF/Houses_SecondAge_1_Level1.gltf",
}

// modelsDir is that folder: OE_3DASSETS, or ./3dassets. "" when the models are
// not in it. It is asked every time, so a folder put there later counts.
func modelsDir() string {
	dir := os.Getenv("OE_3DASSETS")
	if dir == "" {
		dir = "3dassets"
	}
	for _, f := range modelFiles {
		if st, err := os.Stat(filepath.Join(dir, f)); err != nil || !st.Mode().IsRegular() {
			return ""
		}
	}
	return dir
}

// webTag names this build's page files, for the browsers that have them already.
var webTag = sync.OnceValue(func() string {
	h := fnv.New64a()
	fs.WalkDir(openemergence.Web, ".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			b, _ := openemergence.Web.ReadFile(p)
			io.WriteString(h, p)
			h.Write(b)
		}
		return err
	})
	return fmt.Sprintf("W/%q", strconv.FormatUint(h.Sum64(), 36))
})

// serveModel answers /3dassets/. A browser keeps a model for a week without
// asking and asks after that whether it has changed. The folder may hold
// NAME.gz beside NAME: a quarter of the size on the way.
func serveModel(rw http.ResponseWriter, r *http.Request) {
	dir := modelsDir()
	if r.URL.Path == "/3dassets/" { // the pages ask whether there are any
		writeJSON(rw, dir != "")
		return
	}
	if dir == "" || r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.NotFound(rw, r)
		return
	}
	name := path.Clean("/" + strings.TrimPrefix(r.URL.Path, "/3dassets/"))
	f, err := http.Dir(dir).Open(name)
	if err != nil {
		http.NotFound(rw, r)
		return
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || st.IsDir() {
		http.NotFound(rw, r)
		return
	}
	h := rw.Header()
	h.Set("Cache-Control", "public, max-age=604800")
	h.Set("Vary", "Accept-Encoding")
	if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
		if z, err := http.Dir(dir).Open(name + ".gz"); err == nil {
			defer z.Close()
			if zst, err := z.Stat(); err == nil && zst.Mode().IsRegular() {
				h.Set("Content-Encoding", "gzip")
				kind := mime.TypeByExtension(path.Ext(name))
				if kind == "" {
					kind = "application/octet-stream"
				}
				h.Set("Content-Type", kind)
				f, st = z, zst
			}
		}
	}
	http.ServeContent(rw, r, name, st.ModTime(), f)
}
