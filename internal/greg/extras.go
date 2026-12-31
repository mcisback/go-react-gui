package greg

import (
	"flag"
	"fmt"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// extras are what a component can have besides its own file.
type extras struct {
	controller bool // the logic in a file of its own
	style      bool // a stylesheet of its own
	test       bool
	flat       bool // directly in the folder for components, not in one of its own
	yes        bool // no questions
}

const extrasHelp = `
  -controller    with a controller: the logic is in a file of its own, with a method for each event
  -style         with a stylesheet of its own
  -test          with a test`

const flatHelp = `
  -flat          directly into the folder, without one of its own for the component`

func (e *extras) register(f *flag.FlagSet) {
	f.BoolVar(&e.controller, "controller", false, "")
	f.BoolVar(&e.style, "style", false, "")
	f.BoolVar(&e.test, "test", false, "")
	f.BoolVar(&e.flat, "flat", false, "")
	f.BoolVar(&e.yes, "yes", false, "")
	f.BoolVar(&e.yes, "y", false, "")
}

// ask asks for what the flags do not say. -controller=false is an answer, too.
func (e *extras) ask(c *cli, f *flag.FlagSet) error {
	if e.yes || !interactive() {
		return nil
	}
	given := map[string]bool{}
	f.Visit(func(x *flag.Flag) { given[x.Name] = true })
	var err error
	if !given["controller"] && !given["props"] {
		if e.controller, err = c.prompter().confirm("Put its logic into a file of its own, a controller? Small components might not need it.", false); err != nil {
			return err
		}
	}
	if !given["style"] {
		e.style, err = c.prompter().confirm("Give it a stylesheet of its own, too?", false)
	}
	return err
}

// home returns the name of the folder and of the package for a component: loginform for LoginForm.
func home(name string) string {
	folder := joined(name, "", strings.ToLower)
	taken := []string{"main", "internal", "vendor", "testdata", "bin", "dist", // have a meaning for Go or for greg
		"components", "pages", "stores", "hooks", "styles", "context", "errors", "strconv", "testing"} // are imported next to it
	for _, p := range packages {
		taken = append(taken, p[strings.LastIndex(p, "/")+1:])
	}
	if token.IsKeyword(folder) || slices.Contains(taken, folder) {
		folder += "component"
	}
	return folder
}

// settle gives the component a folder of its own, unless it should be flat.
func (t *place) settle(name string, flat bool) error {
	own := home(name)
	if flat || filepath.Base(t.folder) == own {
		return nil
	}
	// It may exist from a time when all components were in one folder.
	files, _ := filepath.Glob(filepath.Join(t.folder, "*.go"))
	for _, f := range files {
		if code, err := os.ReadFile(f); err == nil && slices.Contains(declared(f, code), name) {
			return fmt.Errorf("%s exists already, in %s; choose another name, or replace that one with -flat -force", name, f)
		}
	}
	t.folder = filepath.Join(t.folder, own)
	return nil
}

// local returns the name for a variable that holds the component. It must not hide the package.
func (g *generated) local() string {
	if g.Private == g.Package {
		return g.Private + "View"
	}
	return g.Private
}

// usualFields are what a form begins with if the user just presses Enter.
func usualFields(name string) string {
	has := func(some ...string) bool {
		return slices.ContainsFunc(words(name), func(w string) bool { return slices.Contains(some, strings.ToLower(w)) })
	}
	switch {
	case has("login", "signin") || has("sign", "log") && has("in"):
		return "email:email password:password"
	case has("signup", "register", "registration", "account") || has("sign") && has("up"):
		return "name:text email:email password:password"
	}
	return "name:text email:email"
}
