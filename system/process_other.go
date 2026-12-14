//go:build !linux

package system

import (
	"fmt"
	"runtime"
)

func processUID(_ int) (int, error) {
	return 0, fmt.Errorf("process users are not supported on %s", runtime.GOOS)
}
