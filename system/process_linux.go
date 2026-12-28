package system

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// processUID returns the effective UID of pid from /proc/<pid>/status.
func processUID(pid int) (int, error) {
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/status", pid))
	if err != nil {
		return 0, err
	}
	return parseStatusUID(string(data))
}

// parseStatusUID reads the effective UID from the "Uid:" line of a
// /proc/<pid>/status file, which lists the real, effective, saved set and
// filesystem UIDs in that order.
func parseStatusUID(status string) (int, error) {
	for _, line := range strings.Split(status, "\n") {
		rest, ok := strings.CutPrefix(line, "Uid:")
		if !ok {
			continue
		}
		fields := strings.Fields(rest)
		if len(fields) < 2 {
			return 0, fmt.Errorf("malformed Uid line in process status: %q", line)
		}
		return strconv.Atoi(fields[1])
	}
	return 0, fmt.Errorf("no Uid line in process status")
}
