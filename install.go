package main

import (
	"archive/zip"
	"crypto/sha256"
	"crypto/sha512"
	_ "embed"
	"encoding/json"
	"fmt"
	"hash"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

//go:embed assets.txt
var assets string

func get(url string) (io.ReadCloser, error) {
	req, e := http.NewRequest("GET", url, nil)
	if e != nil {
		return nil, e
	}
	req.Header.Set("User-Agent", "Hearth/0.1 (local Minecraft server manager)")
	r, e := (&http.Client{Timeout: 12 * time.Minute}).Do(req)
	if e != nil {
		return nil, e
	}
	if r.StatusCode != 200 {
		r.Body.Close()
		return nil, fmt.Errorf("%s: %s", req.URL.Host, r.Status)
	}
	return r.Body, nil
}
func digest(r io.Reader, sum string) bool {
	var h hash.Hash = sha256.New()
	if len(sum) == 128 {
		h = sha512.New()
	}
	_, e := io.Copy(h, r)
	return e == nil && fmt.Sprintf("%x", h.Sum(nil)) == sum
}
func fetch(path, url, sum string) error {
	if f, e := os.Open(path); e == nil {
		ok := digest(f, sum)
		f.Close()
		if ok {
			return nil
		}
	}
	say("Downloading " + filepath.Base(path) + " …")
	r, e := get(url)
	if e != nil {
		return e
	}
	defer r.Close()
	f, e := os.CreateTemp(filepath.Dir(path), "download-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	ok := digest(io.TeeReader(io.LimitReader(r, 250<<20), f), sum)
	e = f.Close()
	if !ok || e != nil {
		return fmt.Errorf("download incomplete or checksum mismatch: %s", path)
	}
	return os.Rename(f.Name(), path)
}
func unpack(src, dst string) error {
	z, e := zip.OpenReader(src)
	if e != nil {
		return e
	}
	defer z.Close()
	for _, f := range z.File {
		_, n, _ := strings.Cut(f.Name, "/")
		if n == "" || f.FileInfo().IsDir() {
			continue
		}
		if !filepath.IsLocal(n) {
			return fmt.Errorf("invalid archive path")
		}
		p := filepath.Join(dst, n)
		if e = os.MkdirAll(filepath.Dir(p), 0700); e != nil {
			return e
		}
		r, e := f.Open()
		if e != nil {
			return e
		}
		w, e := os.Create(p)
		if e != nil {
			r.Close()
			return e
		}
		_, e = io.Copy(w, r)
		r.Close()
		ce := w.Close()
		if e != nil {
			return e
		}
		if ce != nil {
			return ce
		}
	}
	return nil
}
func java() (string, error) {
	if runtime.GOOS != "windows" {
		return "java", nil
	}
	p := filepath.Join(root, "runtime", "bin", "java.exe")
	if exists(p) {
		return p, nil
	}
	say("Finding Java 21 for Windows x64 …")
	r, e := get("https://api.adoptium.net/v3/assets/latest/21/hotspot?architecture=x64&image_type=jre&os=windows")
	if e != nil {
		return "", e
	}
	defer r.Close()
	var a []struct {
		Binary struct {
			Pkg struct{ Link, Checksum string } `json:"package"`
		}
	}
	if json.NewDecoder(r).Decode(&a) != nil || len(a) == 0 {
		return "", fmt.Errorf("Java package unavailable")
	}
	q := a[0].Binary.Pkg
	if !strings.HasPrefix(q.Link, "https://github.com/adoptium/") || len(q.Checksum) != 64 {
		return "", fmt.Errorf("unexpected Java package")
	}
	z := filepath.Join(root, "java.zip")
	if e = fetch(z, q.Link, q.Checksum); e != nil {
		return "", e
	}
	tmp, e := os.MkdirTemp(root, "jre-")
	if e != nil {
		return "", e
	}
	defer os.RemoveAll(tmp)
	if e = unpack(z, tmp); e != nil {
		return "", e
	}
	if !exists(filepath.Join(tmp, "bin", "java.exe")) {
		return "", fmt.Errorf("invalid runtime")
	}
	e = os.Rename(tmp, filepath.Join(root, "runtime"))
	if e == nil {
		os.Remove(z)
	}
	return p, e
}
func install(dir string, c Config) error {
	if e := os.MkdirAll(filepath.Join(dir, "plugins"), 0700); e != nil {
		return e
	}
	for _, line := range strings.Split(strings.TrimSpace(assets), "\n") {
		a := strings.Fields(line)
		name := a[0]
		p := filepath.Join(dir, "plugins", name+".jar")
		if name == "paper" {
			p = filepath.Join(dir, "paper.jar")
		} else if !c.Mobile && (name == "geyser" || name == "floodgate") {
			if exists(p) {
				if e := os.Remove(p); e != nil {
					return e
				}
			}
			continue
		}
		if e := fetch(p, a[1], a[2]); e != nil {
			return e
		}
	}
	return nil
}
