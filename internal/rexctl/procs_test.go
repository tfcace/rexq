package rexctl

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestProcExe(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux procfs lookup")
	}
	want, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if got := procExe(os.Getpid()); got != want {
		t.Errorf("procExe(self) = %q, want %q", got, want)
	}
}

func TestListCwdsWithoutLsof(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux procfs lookup")
	}
	t.Setenv("PATH", "")
	dir := filepath.Join(t.TempDir(), "work\nspace")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	want, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	pid := os.Getpid()
	if got, err := listCwds(context.Background(), []int{pid}); err != nil || got[pid] != want {
		t.Fatalf("cwd = %q, err = %v, want %q", got[pid], err, want)
	}
	// A missing cwd must not masquerade as a complete result.
	if got, err := listCwds(context.Background(), []int{-1, pid}); !errors.Is(err, os.ErrNotExist) || got[pid] != want || len(got) != 1 {
		t.Errorf("partial lookup = %v, %v; want self and a missing PID error", got, err)
	}
}
