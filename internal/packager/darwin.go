package packager

import (
	"encoding/xml"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/mcisback/go-react-gui/internal/appicon"
)

// bundle makes an application bundle.
func (a *app) bundle(temp, program string) (string, error) {
	data, err := os.ReadFile(program)
	if err != nil {
		return "", err
	}
	var plist strings.Builder
	plist.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
`)
	for _, entry := range [][2]string{
		{"CFBundleInfoDictionaryVersion", "6.0"},
		{"CFBundlePackageType", "APPL"},
		{"CFBundleExecutable", a.program},
		{"CFBundleIdentifier", a.ID},
		{"CFBundleName", a.Name},
		{"CFBundleDisplayName", a.Name},
		{"CFBundleIconFile", "icon"},
		{"CFBundleShortVersionString", a.Version},
		{"CFBundleVersion", a.Version},
		{"NSPrincipalClass", "NSApplication"},
	} {
		plist.WriteString("\t<key>" + entry[0] + "</key>\n\t<string>")
		xml.EscapeText(&plist, []byte(entry[1]))
		plist.WriteString("</string>\n")
	}
	plist.WriteString("\t<key>NSHighResolutionCapable</key>\n\t<true/>\n\t<key>NSSupportsAutomaticGraphicsSwitching</key>\n\t<true/>\n</dict>\n</plist>\n")

	name := a.Name + ".app"
	root := filepath.Join(temp, name)
	if err := tree(root, map[string][]byte{
		"Contents/Info.plist":          []byte(plist.String()),
		"Contents/PkgInfo":             []byte("APPL????"),
		"Contents/Resources/icon.icns": appicon.ICNS(a.icons(appicon.IcnsSizes)),
		"Contents/Resources/" + marker: nil,
		"Contents/MacOS/" + a.program:  data,
	}, "Contents/MacOS/"+a.program); err != nil {
		return "", err
	}
	if runtime.GOOS == "darwin" {
		// A signature without identity, which is enough on this computer. Go has only signed the
		// program itself, as far as it is necessary to run it.
		if out, err := exec.Command("codesign", "--force", "--sign", "-", root).CombinedOutput(); err != nil {
			return "", fmt.Errorf("codesign: %w\n%s", err, out)
		}
	}
	return name, nil
}
