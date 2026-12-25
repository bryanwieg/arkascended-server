// Package arkcontainer loads the ARK server image build recipe from a folder.
package arkcontainer

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing/fstest"
)

// BaseImageRepo is where CI publishes the base image (base.dockerfile).
const BaseImageRepo = "ghcr.io/bryanwieg/ark-server-base"

// Recipe is an image build recipe held in memory.
type Recipe struct {
	files fstest.MapFS
}

// Load reads the recipe at the root of fsys; files that are not part of a recipe are ignored.
func Load(fsys fs.FS) (*Recipe, error) {
	r := &Recipe{files: fstest.MapFS{}}
	for _, name := range []string{".dockerignore", "base.dockerfile", "dockerfile", "dockerfile.files", "dockerfile.labels"} {
		if err := r.loadFile(fsys, name); err != nil {
			return nil, fmt.Errorf("load recipe: %w", err)
		}
	}
	for _, dir := range []string{"files", "scripts"} {
		if err := r.loadDir(fsys, dir); err != nil {
			return nil, fmt.Errorf("load recipe: %w", err)
		}
	}
	return r, nil
}

func (r *Recipe) loadFile(fsys fs.FS, name string) error {
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		return err
	}
	mode := fs.FileMode(0o644)
	if ext := path.Ext(name); ext == ".sh" || ext == ".py" {
		mode = 0o755
	}
	r.files[name] = &fstest.MapFile{Data: data, Mode: mode}
	return nil
}

func (r *Recipe) loadDir(fsys fs.FS, dir string) error {
	before := len(r.files)
	err := fs.WalkDir(fsys, dir, func(name string, entry fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case leftOut(name) && entry.IsDir():
			return fs.SkipDir
		case leftOut(name) || entry.IsDir():
			return nil
		}
		return r.loadFile(fsys, name)
	})
	if err != nil {
		return err
	}
	// A file named like the folder loads as itself, not as a file under it.
	if _, isFile := r.files[dir]; isFile || len(r.files) == before {
		return fmt.Errorf("%s: not a folder with files", dir)
	}
	return nil
}

// leftOut drops dot and underscore names under files/ because the IDs of already
// built images were computed without them. files/work is SteamCMD's ~12 GB download folder.
func leftOut(name string) bool {
	base := path.Base(name)
	hidden := strings.HasPrefix(base, ".") || strings.HasPrefix(base, "_")
	return base == "__pycache__" || name == "files/work" || hidden && strings.HasPrefix(name, "files/")
}

// ID identifies the whole recipe; ark-server images are tagged with it.
func (r *Recipe) ID() string {
	return recipeHash(r.files, ".")
}

// FilesID identifies only what decides the server files layers.
func (r *Recipe) FilesID() string {
	return recipeHash(r.files, "base.dockerfile", "dockerfile.files", "files")
}

// BaseImageRef returns BaseImageRepo tagged with the first 12 hex characters of
// sha256(base.dockerfile), so each recipe maps to exactly one base image.
func (r *Recipe) BaseImageRef() string {
	sum := sha256.Sum256(r.files["base.dockerfile"].Data)
	return BaseImageRepo + ":" + hex.EncodeToString(sum[:])[:12]
}

// Extract writes the recipe to dir, replacing dir's previous contents.
func (r *Recipe) Extract(dir string) error {
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	for name, file := range r.files {
		target := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(target, file.Data, file.Mode); err != nil {
			return err
		}
	}
	return nil
}

// recipeHash returns the first 12 hex characters of sha256 over the path and contents
// of every file under roots, in order.
func recipeHash(fsys fs.FS, roots ...string) string {
	h := sha256.New()
	for _, root := range roots {
		err := fs.WalkDir(fsys, root, func(name string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			data, err := fs.ReadFile(fsys, name)
			if err != nil {
				return err
			}
			fmt.Fprintf(h, "%s\x00%d\x00", name, len(data))
			h.Write(data)
			return nil
		})
		if err != nil {
			panic(err) // Load read every root into memory
		}
	}
	return hex.EncodeToString(h.Sum(nil))[:12]
}
