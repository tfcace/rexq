//go:build linux

package rexctl

import (
	"context"
	"os"
	"strconv"
	"strings"
)

// procExe is a pid's executable path, which ps prints in comm on macOS but
// not on Linux: there comm holds the executable's name alone, so the path
// comes from /proc. Claude Code running as its versioned binary is the case
// that needs it, since its comm is the version number.
func procExe(pid int) string {
	p, err := os.Readlink("/proc/" + strconv.Itoa(pid) + "/exe")
	if err != nil {
		return ""
	}
	// A binary replaced or deleted under a running process is "path
	// (deleted)".
	return strings.TrimSuffix(p, " (deleted)")
}

// Keep partial results, but let RunningIn confirm that unreadable pids
// have exited before it allows a resume.
func listCwds(ctx context.Context, pids []int) (map[int]string, error) {
	cwds := make(map[int]string, len(pids))
	var firstErr error
	for _, pid := range pids {
		if err := ctx.Err(); err != nil {
			return cwds, err
		}
		cwd, err := os.Readlink("/proc/" + strconv.Itoa(pid) + "/cwd")
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		cwds[pid] = cwd
	}
	return cwds, firstErr
}
