package plugins

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/beego/beego/v2/server/web"
)

func TestLoadPluginsMissingDirectory(t *testing.T) {
	if err := LoadPlugins(filepath.Join(t.TempDir(), "missing")); err != nil {
		t.Fatalf("missing optional plugin directory returned error: %v", err)
	}
}

func TestLoadPluginsRejectsFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "plugins")
	if err := os.WriteFile(path, []byte("not a directory"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := LoadPlugins(path); err == nil {
		t.Fatal("plugin file path was accepted")
	}
}

func TestRunModule(t *testing.T) {
	python := fakePython(t)
	setPython(t, python)

	if err := RunModule("success", "PreComment", map[string]string{"text": "quote'\"\nline"}); err != nil {
		t.Fatalf("RunModule success returned error: %v", err)
	}
	if err := RunModule("reject", "PreComment", "value"); err == nil || !strings.Contains(err.Error(), "returns 1") {
		t.Fatalf("RunModule rejection error = %v", err)
	}
	if err := RunModule("crash", "PreComment", "value"); err == nil {
		t.Fatal("RunModule process failure returned nil")
	}
	if err := RunModule("success", "PreComment", make(chan int)); err == nil || !strings.Contains(err.Error(), "encode plugin payload") {
		t.Fatalf("RunModule encoding error = %v", err)
	}

	setPython(t, "")
	if err := RunModule("success", "PreComment", "value"); err == nil || err.Error() != "Python is missing" {
		t.Fatalf("missing Python error = %v", err)
	}
}

func TestLoadPluginsAndCallback(t *testing.T) {
	setPython(t, fakePython(t))
	pluginDirectory := t.TempDir()
	if err := os.WriteFile(filepath.Join(pluginDirectory, "moderation.py"), []byte("# fixture"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pluginDirectory, "README.txt"), []byte("ignored"), 0o600); err != nil {
		t.Fatal(err)
	}

	previousHooks := Hooks
	Hooks = NewHooksHolder()
	t.Cleanup(func() { Hooks = previousHooks })
	if err := LoadPlugins(pluginDirectory); err != nil {
		t.Fatal(err)
	}
	if got := Hooks.hooks["PreComment"]; len(got) != 1 || got[0] != "moderation" {
		t.Fatalf("registered hooks = %#v", got)
	}
	if err := Hooks.Callback("PreComment", "allowed"); err != nil {
		t.Fatalf("callback returned error: %v", err)
	}

	setPython(t, "")
	if err := LoadPlugins(t.TempDir()); err == nil || err.Error() != "Python is missing" {
		t.Fatalf("empty directory without Python error = %v", err)
	}
}

func TestLoadPluginsInvalidRegistrationOutput(t *testing.T) {
	python := filepath.Join(t.TempDir(), "python")
	writeExecutable(t, python, "#!/bin/sh\necho not-json\n")
	setPython(t, python)
	directory := t.TempDir()
	if err := os.WriteFile(filepath.Join(directory, "bad.py"), []byte("# fixture"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := LoadPlugins(directory); err == nil || !strings.Contains(err.Error(), "decode hooks") {
		t.Fatalf("invalid registration output error = %v", err)
	}
}

func fakePython(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "python")
	writeExecutable(t, path, `#!/bin/sh
module="$3"
hook="$4"
if [ -z "$hook" ]; then
  printf '["PreComment"]\n'
  exit 0
fi
case "$module" in
  success|moderation) cat >/dev/null; printf '0\n' ;;
  reject) cat >/dev/null; printf '1\n' ;;
  crash) exit 7 ;;
  *) exit 8 ;;
esac
`)
	return path
}

func setPython(t *testing.T, value string) {
	t.Helper()
	previous := web.AppConfig.DefaultString("python", "")
	if err := web.AppConfig.Set("python", value); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = web.AppConfig.Set("python", previous) })
}

func writeExecutable(t *testing.T, path, contents string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("shell fixture is not supported on Windows")
	}
	if err := os.WriteFile(path, []byte(contents), 0o700); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(path); err != nil || info.Mode()&0o111 == 0 {
		t.Fatalf("fixture is not executable: %v", errors.Join(err))
	}
}
