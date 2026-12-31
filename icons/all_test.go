package icons

import (
	"os"
	"regexp"
	"testing"
)

func TestAll(t *testing.T) {
	source, err := os.ReadFile("icons.go")
	if err != nil {
		t.Fatal(err)
	}
	all := All()
	var want []string
	for _, m := range regexp.MustCompile(`(?m)^\t([A-Z]\w+)\s*= &Icon\{`).FindAllSubmatch(source, -1) {
		want = append(want, string(m[1]))
	}
	if len(want) == 0 || len(want) != len(all) {
		t.Fatalf("%d of %d icons", len(all), len(want))
	}
	for i, icon := range all {
		if icon.Name != want[i] {
			t.Errorf("%s instead of %s", icon.Name, want[i])
		}
		if _, err := icon.Icon.Path(); err != nil {
			t.Errorf("%s: %v", icon.Name, err)
		}
	}
}
