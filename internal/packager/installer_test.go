package packager

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestDeb(t *testing.T) {
	program(t)
	o := Options{Package: ".", OS: "linux", Arch: "amd64", Version: "1.2.3", ID: "com.example.Hello"}
	if _, err := Installer(o); err == nil || !strings.Contains(err.Error(), "there is no package yet") {
		t.Errorf("without a package: %v", err)
	}
	if _, err := Build(o); err != nil {
		t.Fatal(err)
	}
	file, err := Installer(o)
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join("dist", "hello-world_1.2.3_amd64.deb"); file != want {
		t.Errorf("%s, want %s", file, want)
	}
	if _, err := exec.LookPath("dpkg-deb"); err != nil {
		t.Skip("there is no dpkg-deb to check it")
	}
	out, err := exec.Command("dpkg-deb", "-f", file, "Package", "Version", "Architecture").CombinedOutput()
	if want := "Package: com.example.hello\nVersion: 1.2.3\nArchitecture: amd64\n"; err != nil || string(out) != want {
		t.Errorf("%v\n%s", err, out)
	}
	if out, err := exec.Command("dpkg-deb", "-x", file, "root").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if info, err := os.Stat("root/opt/com.example.Hello/hello-world"); err != nil || info.Mode()&0o111 == 0 {
		t.Errorf("the program: %v, %v", info, err)
	}
	entry, err := os.ReadFile("root/usr/share/applications/com.example.Hello.desktop")
	if err != nil || !strings.Contains(string(entry), "\nExec=/opt/com.example.Hello/hello-world\n") {
		t.Errorf("%v\n%s", err, entry)
	}
}

func TestSetup(t *testing.T) {
	program(t)
	o := Options{Package: ".", OS: "windows", Arch: "amd64", Version: "1.2", Name: "Größe $1", ID: "com.example.goreactgui-test"}
	if _, err := Build(o); err != nil {
		t.Fatal(err)
	}
	file, err := Installer(o)
	onServer := runtime.GOOS == "windows" && os.Getenv("CI") != "" // where NSIS has to be
	if err != nil && strings.Contains(err.Error(), "NSIS") && !onServer {
		t.Skip("NSIS is not installed")
	}
	if err != nil {
		t.Fatal(err)
	}
	if left, _ := filepath.Glob("dist/.installer-*"); len(left) > 0 {
		t.Errorf("files are left: %v", left)
	}
	if !onServer {
		return // it would change the computer
	}
	run := func(name string, args ...string) {
		t.Helper()
		if out, err := exec.Command(name, args...).CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", name, err, out)
		}
	}
	installed := filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", o.Name)
	link := filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Windows", "Start Menu", "Programs", o.Name+".lnk")
	key := `HKCU\Software\Microsoft\Windows\CurrentVersion\Uninstall\` + o.ID
	for range 2 { // the second time, it is an update
		run(file, "/S")
		run(filepath.Join(installed, o.Name+".exe"))
		run("reg", "query", key, "/v", "DisplayVersion")
		if _, err := os.Stat(link); err != nil {
			t.Error(err)
		}
	}
	run(filepath.Join(installed, "uninstall.exe"), "/S")
	// It goes on in a copy of itself.
	for end := time.Now().Add(20 * time.Second); time.Now().Before(end); time.Sleep(100 * time.Millisecond) {
		if _, err := os.Stat(installed); os.IsNotExist(err) {
			break
		}
	}
	for _, path := range []string{installed, link} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("%s is left: %v", path, err)
		}
	}
	if exec.Command("reg", "query", key).Run() == nil {
		t.Error("the entry in the list of programs is left")
	}
}

func TestNoInstallerForMacs(t *testing.T) {
	program(t)
	if _, err := Installer(Options{Package: ".", OS: "darwin", Arch: "arm64"}); err == nil || !strings.Contains(err.Error(), ".zip") {
		t.Errorf("%v", err)
	}
}
