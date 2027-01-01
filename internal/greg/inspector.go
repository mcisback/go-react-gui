package greg

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// addPackage lets the application contain a package for development. It is added while compiling, so the project does not
// have to know about it. The result is a file for the flag -overlay of go build.
func (c *cli) addPackage(p *project, temp, name string) (overlay string, err error) {
	extra := filepath.Join(temp, name+".go")
	if err := os.WriteFile(extra, []byte("package main\n\nimport _ \""+framework+"/"+name+"\"\n"), 0o644); err != nil {
		return "", err
	}
	data, err := json.Marshal(map[string]any{"Replace": map[string]string{filepath.Join(c.absolute(p.Main), "greg_"+name+".go"): extra}})
	if err != nil {
		return "", err
	}
	overlay = filepath.Join(temp, name+".json")
	return overlay, os.WriteFile(overlay, data, 0o644)
}

// inspector prepares an application for being started with the inspector.
func (c *cli) inspector(p *project, temp string) (overlay string, env []string, err error) {
	overlay, err = c.addPackage(p, temp, "inspector")
	return overlay, []string{"GOREACTGUI_INSPECTOR=" + filepath.Join(temp, "inspector-window.json")}, err
}
