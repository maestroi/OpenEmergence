package sim_test

import (
	"syscall"
	"testing"
	"time"
)

// cpuTime is the processor time this process has used. The speed tests compare
// two runs by it and not by the clock: verify.sh runs other tests beside them,
// and waiting for a free core is not the game being slow.
func cpuTime(t *testing.T) time.Duration {
	t.Helper()
	var u syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &u); err != nil {
		t.Fatal(err)
	}
	return time.Duration(u.Utime.Nano() + u.Stime.Nano())
}
