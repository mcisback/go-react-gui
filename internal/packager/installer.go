package packager

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"image"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/mcisback/go-react-gui/internal/appicon"
)

// Installer makes an installer from the package that Build has made with the same options: a setup program for Windows, and a
// .deb for Debian, Ubuntu and others. It returns the path of the result. The program inside is the one in the package, so it
// can be signed before.
func Installer(o Options) (string, error) {
	a, err := prepare(o)
	if err != nil {
		return "", err
	}
	switch a.OS {
	case "windows":
		return a.setup()
	case "linux":
		return a.deb()
	}
	return "", errors.New("there are no installers for macOS: people drag the application into the folder Applications. Send it as a .zip")
}

func missing(err error) error {
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("there is no package yet: %w", err)
	}
	return err
}

// setupScript is for NSIS. It installs for the current user, which needs no administrator. Data of the application stays when it
// is removed.
const setupScript = `Unicode true
Name "{name}"
OutFile "setup.exe"
InstallDir "$LOCALAPPDATA\Programs\{name}"
RequestExecutionLevel user
SetCompressor /SOLID lzma
Icon "setup.ico"
UninstallIcon "setup.ico"
!include MUI2.nsh
!define MUI_ICON "setup.ico"
!define MUI_UNICON "setup.ico"
!define MUI_FINISHPAGE_RUN "$INSTDIR\{name}.exe"
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"
VIProductVersion "{version4}"
VIAddVersionKey "ProductName" "{name}"
VIAddVersionKey "FileDescription" "{name} Setup"
VIAddVersionKey "FileVersion" "{version}"
VIAddVersionKey "ProductVersion" "{version}"
VIAddVersionKey "LegalCopyright" ""
!define KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\{id}"

Section
	SetOutPath "$INSTDIR"
	File "/oname={name}.exe" "program.exe"
	WriteUninstaller "$INSTDIR\uninstall.exe"
	CreateShortcut "$SMPROGRAMS\{name}.lnk" "$INSTDIR\{name}.exe"
	WriteRegStr HKCU "${KEY}" "DisplayName" "{name}"
	WriteRegStr HKCU "${KEY}" "DisplayVersion" "{version}"
	WriteRegStr HKCU "${KEY}" "DisplayIcon" "$INSTDIR\{name}.exe"
	WriteRegStr HKCU "${KEY}" "InstallLocation" "$INSTDIR"
	WriteRegStr HKCU "${KEY}" "UninstallString" '"$INSTDIR\uninstall.exe"'
	WriteRegStr HKCU "${KEY}" "QuietUninstallString" '"$INSTDIR\uninstall.exe" /S'
	WriteRegDWORD HKCU "${KEY}" "EstimatedSize" {size}
	WriteRegDWORD HKCU "${KEY}" "NoModify" 1
	WriteRegDWORD HKCU "${KEY}" "NoRepair" 1
SectionEnd

Section "Uninstall"
	Delete "$INSTDIR\{name}.exe"
	Delete "$INSTDIR\uninstall.exe"
	RMDir "$INSTDIR"
	Delete "$SMPROGRAMS\{name}.lnk"
	DeleteRegKey HKCU "${KEY}"
SectionEnd
`

func (a *app) setup() (string, error) {
	program, err := os.ReadFile(filepath.Join(a.Output, a.Name+".exe"))
	if err != nil {
		return "", missing(err)
	}
	nsis, err := exec.LookPath("makensis")
	if err != nil {
		// The installer of NSIS for Windows does not add it to the PATH.
		nsis = filepath.Join(os.Getenv("ProgramFiles(x86)"), "NSIS", "makensis.exe")
		if _, err := os.Stat(nsis); err != nil {
			return "", errors.New(`installers for Windows need the free program NSIS. Install it, and try again:
  Windows:        winget install NSIS.NSIS
  macOS:          brew install makensis
  Debian, Ubuntu: sudo apt install nsis`)
		}
	}
	temp, err := os.MkdirTemp(a.Output, ".installer-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(temp)
	version := strings.Split(a.Version, ".")
	for len(version) < 4 {
		version = append(version, "0")
	}
	script := strings.NewReplacer(
		"{name}", strings.ReplaceAll(a.Name, "$", "$$"), "{id}", a.ID, "{version}", a.Version, "{version4}", strings.Join(version, "."), "{size}", fmt.Sprint(len(program)>>10),
	).Replace(setupScript)
	if err := tree(temp, map[string][]byte{
		"program.exe": program, "setup.ico": ico(a.icons(appicon.IcoSizes)), "setup.nsi": []byte("\ufeff" + script),
	}); err != nil {
		return "", err
	}
	c := exec.Command(nsis, "-V2", "setup.nsi")
	c.Dir = temp
	if out, err := c.CombinedOutput(); err != nil {
		return "", fmt.Errorf("makensis: %w\n%s", err, out)
	}
	result := filepath.Join(a.Output, a.Name+" Setup.exe")
	return result, os.Rename(filepath.Join(temp, "setup.exe"), result)
}

// ico returns an icon file.
func ico(icons []*image.NRGBA) []byte {
	head := le.AppendUint16(le.AppendUint16(le.AppendUint16(nil, 0), 1), uint16(len(icons)))
	var body []byte
	for _, img := range icons {
		data, side := appicon.Resource(img), byte(img.Rect.Dx()) // 0 means 256
		head = append(head, side, side, 0, 0, 1, 0, 32, 0)
		head = le.AppendUint32(le.AppendUint32(head, uint32(len(data))), uint32(6+16*len(icons)+len(body)))
		body = append(body, data...)
	}
	return append(head, body...)
}

// deb makes a package from the folder for Linux. The program goes into a folder of its own in /opt, where it cannot collide
// with one of the system.
func (a *app) deb() (string, error) {
	arch := map[string]string{"386": "i386"}[a.Arch]
	if arch == "" {
		arch = a.Arch
	}
	root := filepath.Join(a.Output, fmt.Sprintf("%s-linux-%s", a.program, a.Arch))
	folder := "opt/" + a.ID
	now := time.Now()
	var data bytes.Buffer
	zip := gzip.NewWriter(&data)
	files := tar.NewWriter(zip)
	made := map[string]bool{}
	size := 0
	add := func(name string, content []byte, mode int64) error {
		for i, r := range name { // the folders around it
			if r == '/' && !made[name[:i]] {
				made[name[:i]] = true
				if err := files.WriteHeader(&tar.Header{Typeflag: tar.TypeDir, Name: "./" + name[:i] + "/", Mode: 0o755, ModTime: now}); err != nil {
					return err
				}
			}
		}
		size += len(content)
		if err := files.WriteHeader(&tar.Header{Name: "./" + name, Mode: mode, Size: int64(len(content)), ModTime: now}); err != nil {
			return err
		}
		_, err := files.Write(content)
		return err
	}
	program, err := os.ReadFile(filepath.Join(root, "bin", a.program))
	if err != nil {
		return "", missing(err)
	}
	if err := add(folder+"/"+a.program, program, 0o755); err != nil {
		return "", err
	}
	share := filepath.Join(root, "share")
	err = filepath.WalkDir(share, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if strings.HasSuffix(path, ".desktop") {
			content = bytes.Replace(content, []byte("\nExec="+a.program+"\n"), []byte("\nExec=/"+folder+"/"+a.program+"\n"), 1)
		}
		name, err := filepath.Rel(share, path)
		if err != nil {
			return err
		}
		return add("usr/share/"+filepath.ToSlash(name), content, 0o644)
	})
	if err = errors.Join(err, files.Close(), zip.Close()); err != nil {
		return "", err
	}

	control := fmt.Sprintf("Package: %s\nVersion: %s\nArchitecture: %s\nMaintainer: %s\nInstalled-Size: %d\nSection: misc\nPriority: optional\nDescription: %s\n",
		strings.ToLower(a.ID), a.Version, arch, a.Name, size>>10, a.Name)
	var info bytes.Buffer
	zip = gzip.NewWriter(&info)
	files = tar.NewWriter(zip)
	err = files.WriteHeader(&tar.Header{Name: "./control", Mode: 0o644, Size: int64(len(control)), ModTime: now})
	_, err2 := files.Write([]byte(control))
	if err := errors.Join(err, err2, files.Close(), zip.Close()); err != nil {
		return "", err
	}

	// The package is an archive in the format of ar.
	out := []byte("!<arch>\n")
	for _, part := range []struct {
		name string
		data []byte
	}{{"debian-binary", []byte("2.0\n")}, {"control.tar.gz", info.Bytes()}, {"data.tar.gz", data.Bytes()}} {
		out = fmt.Appendf(out, "%-16s%-12d%-6d%-6d%-8s%-10d`\n", part.name, now.Unix(), 0, 0, "100644", len(part.data))
		out = append(out, part.data...)
		if len(part.data)%2 == 1 {
			out = append(out, '\n')
		}
	}
	result := filepath.Join(a.Output, fmt.Sprintf("%s_%s_%s.deb", a.program, a.Version, arch))
	return result, os.WriteFile(result, out, 0o644)
}
