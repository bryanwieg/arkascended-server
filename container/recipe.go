package arkcontainer

import "io/fs"

// Recipe is an image build recipe held in memory.
type Recipe struct{}

// Load reads the recipe at the root of fsys; files that are not part of a recipe are ignored.
func Load(fsys fs.FS) (*Recipe, error) {
	return &Recipe{}, nil
}

// ID identifies the whole recipe; ark-server images are tagged with it.
func (r *Recipe) ID() string {
	return "000000000000"
}

// FilesID identifies only what decides the server files layers.
func (r *Recipe) FilesID() string {
	return "000000000000"
}

func (r *Recipe) BaseImageRef() string {
	return BaseImageRepo + ":000000000000"
}

// Extract writes the recipe to dir, replacing dir's previous contents.
func (r *Recipe) Extract(dir string) error {
	return nil
}
