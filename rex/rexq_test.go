package rex

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The module runs inside Rex, so these tests load it with the real
// `rex config check`, which needs no server. They skip where rex isn't
// installed.

// place writes the module, as it is in the repository, to path.
func place(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(Module), 0o644); err != nil {
		t.Fatal(err)
	}
}

// wantBin loads the module through the config in dir, with luaDir on
// package.path, and fails unless the binary it would run is want.
func wantBin(t *testing.T, dir, luaDir, want string) {
	t.Helper()
	rex, err := exec.LookPath("rex")
	if err != nil {
		t.Skip("no rex on PATH")
	}
	init := filepath.Join(dir, "init.lua")
	src := fmt.Sprintf("package.path = %q .. package.path\n"+
		"local m = require(\"rexq\")\n"+
		"if m.bin ~= %q then error(\"bin is \" .. tostring(m.bin), 0) end\n",
		luaDir+"/?.lua;", want)
	if err := os.WriteFile(init, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(rex, "config", "check", init).CombinedOutput()
	if err == nil {
		return
	}
	// The report is long; only its error lines say what went wrong.
	var errs []string
	for line := range strings.SplitSeq(string(out), "\n") {
		if strings.HasPrefix(line, "error:") {
			errs = append(errs, line)
		}
	}
	if len(errs) == 0 {
		errs = []string{string(out)}
	}
	t.Errorf("rex config check: %v\n%s", err, strings.Join(errs, "\n"))
}

// A release archive, which rexpkg unpacks as it is, has the module in
// lua/ and the binary in bin/ beside it, with no path written in.
func TestModuleFindsTheBinaryOfAReleaseArchive(t *testing.T) {
	root := t.TempDir()
	place(t, filepath.Join(root, "lua", "rexq.lua"))
	bin := filepath.Join(root, "bin", "rexq")
	if err := os.MkdirAll(filepath.Dir(bin), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bin, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	wantBin(t, t.TempDir(), filepath.Join(root, "lua"), bin)
}

// Anywhere else, the binary is the one in the module's BIN line, which
// rexq install writes.
func TestModuleKeepsItsBinLineElsewhere(t *testing.T) {
	// Beside init.lua, where rexq install puts it.
	dir := t.TempDir()
	place(t, filepath.Join(dir, "rexq.lua"))
	wantBin(t, dir, dir, "rexq")

	// In a lua/ folder with no binary beside it.
	root := t.TempDir()
	place(t, filepath.Join(root, "lua", "rexq.lua"))
	wantBin(t, t.TempDir(), filepath.Join(root, "lua"), "rexq")
}
