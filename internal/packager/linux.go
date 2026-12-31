package packager

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/mcisback/go-react-gui/internal/appicon"
)

// installer copies the folder to the place where the desktop looks for applications.
const installer = `#!/bin/sh
# Installs %[1]s for the current user, or for everybody with: sudo ./install.sh /usr/local
# To remove it again: ./install.sh --remove [/usr/local]
set -e
cd "$(dirname "$0")"
remove=
if [ "$1" = --remove ]; then remove=1; shift; fi
prefix=${1:-$HOME/.local}
case $prefix in /*) ;; *) echo "The folder must start with /: $prefix" >&2; exit 1 ;; esac

find bin share -type f | while read -r file; do
	if [ -n "$remove" ]; then
		rm -f "$prefix/$file"
	else
		mkdir -p "$prefix/$(dirname "$file")"
		mode=644
		case $file in bin/*) mode=755 ;; esac
		install -m $mode "$file" "$prefix/$file"
	fi
done
if [ -z "$remove" ]; then
	# The menu may not know the folder of programs.
	escaped=$(printf %%s "$prefix" | sed 's/[&|\\]/\\&/g')
	sed "s|^Exec=.*|Exec=\"$escaped/bin/%[2]s\"|" share/applications/%[3]s.desktop >"$prefix/share/applications/%[3]s.desktop"
fi
# Desktops notice the change without these, but some only later.
update-desktop-database "$prefix/share/applications" 2>/dev/null || true
gtk-update-icon-cache -q -t -f "$prefix/share/icons/hicolor" 2>/dev/null || true
if [ -n "$remove" ]; then echo "Removed from $prefix"; else echo "Installed in $prefix"; fi
`

// linux makes a folder that follows the layout of /usr, with a script that installs it.
func (a *app) linux(temp, program string) (string, error) {
	data, err := os.ReadFile(program)
	if err != nil {
		return "", err
	}
	entry := "[Desktop Entry]\nType=Application\nVersion=1.5\nName=" + strings.ReplaceAll(a.Name, `\`, `\\`) +
		"\nExec=" + a.program + "\nIcon=" + a.ID + "\nTerminal=false\nCategories=Utility;\nStartupWMClass=" + a.ID + "\n"
	files := map[string][]byte{
		marker:             nil,
		"install.sh":       fmt.Appendf(nil, installer, a.Name, a.program, a.ID),
		"bin/" + a.program: data,
		"share/applications/" + a.ID + ".desktop": []byte(entry),
	}
	for i, img := range a.icons(appicon.MenuSizes) {
		n := appicon.MenuSizes[i]
		files[fmt.Sprintf("share/icons/hicolor/%dx%d/apps/%s.png", n, n, a.ID)] = appicon.PNG(img)
	}
	name := fmt.Sprintf("%s-linux-%s", a.program, a.Arch)
	return name, tree(filepath.Join(temp, name), files, "install.sh", "bin/"+a.program)
}
