// Docgen writes the pages in docs/reference from the comments in the source code and from the help
// of greg:
//
//	go run ./internal/docgen
//
// It fails if something public has no description.
package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	log.SetFlags(0)
	pages, missing := generate(".")
	for name, text := range pages {
		if err := os.WriteFile(filepath.Join("docs", "reference", name), []byte(text), 0o644); err != nil {
			log.Fatal(err)
		}
		fmt.Println("docs/reference/" + name)
	}
	if len(missing) > 0 {
		log.Fatalf("%d descriptions are missing:\n%s", len(missing), strings.Join(missing, "\n"))
	}
}
