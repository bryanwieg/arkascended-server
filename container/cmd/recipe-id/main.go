// Command recipe-id prints the ID of a recipe folder, so .github/build-image.sh tags
// and labels its images exactly like ark-cli's local builds.
package main

import (
	"log"
	"os"

	arkcontainer "ark-container"
)

func main() {
	log.SetFlags(0)
	if len(os.Args) != 2 {
		log.Fatal("usage: recipe-id <recipe folder>")
	}
	recipe, err := arkcontainer.Load(os.DirFS(os.Args[1]))
	if err != nil {
		log.Fatalf("%s: %v", os.Args[1], err) //nolint:gosec // G706: the path is the caller's own argument
	}
	_, _ = os.Stdout.WriteString(recipe.ID() + "\n") // a build tool, not CLI output
}
