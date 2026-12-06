//go:build !linux

package rexctl

import (
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// procExe is empty here: ps prints the executable's path in comm on the
// systems rexq runs on besides Linux, so nothing is missing.
func procExe(int) string { return "" }

// lsof exits 1 when a pid is gone, so keep the directories it did report.
func listCwds(ctx context.Context, pids []int) (map[int]string, error) {
	list := make([]string, len(pids))
	for i, pid := range pids {
		list[i] = strconv.Itoa(pid)
	}
	out, err := exec.CommandContext(ctx, "lsof", "-a", "-d", "cwd", "-Fn", "-p", strings.Join(list, ",")).Output()
	if err != nil {
		err = fmt.Errorf("lsof: %w", err)
	}
	return parseCwds(out), err
}
