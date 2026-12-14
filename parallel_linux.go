package psalm

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"syscall"
	"unsafe"
)

const (
	schedFIFO        = 1
	schedResetOnFork = 0x40000000 // threads made from this one are ordinary again
	rlimitRTTime     = 15
	rtTimeMax        = 200_000 // microseconds, the most rtkit accepts as usually set up
	rtkitPriorityMax = 20      // the same for the priority
)

func threadID() int { return syscall.Gettid() }

// realtimeThread gives a thread of this process real-time priority: by itself where the user may
// (an rtprio limit, as for an audio group), otherwise through rtkit, as PipeWire does
func realtimeThread(tid, priority int) error {
	param := struct{ priority int32 }{int32(priority)}
	_, _, errno := syscall.Syscall(syscall.SYS_SCHED_SETSCHEDULER, uintptr(tid), schedFIFO|schedResetOnFork, uintptr(unsafe.Pointer(&param)))
	if errno == 0 {
		return nil
	}
	// rtkit only helps a process that limits how long a real-time thread runs on end
	var limit syscall.Rlimit
	if err := syscall.Getrlimit(rlimitRTTime, &limit); err != nil {
		return fmt.Errorf("psalm: real-time priority: %w", err)
	}
	if limit.Max > rtTimeMax {
		limit = syscall.Rlimit{Cur: min(limit.Cur, rtTimeMax), Max: rtTimeMax}
		if err := syscall.Setrlimit(rlimitRTTime, &limit); err != nil {
			return fmt.Errorf("psalm: real-time priority: %w", err)
		}
	}
	out, err := exec.Command("busctl", "--system", "call", "org.freedesktop.RealtimeKit1",
		"/org/freedesktop/RealtimeKit1", "org.freedesktop.RealtimeKit1", "MakeThreadRealtimeWithPID",
		"ttu", strconv.Itoa(os.Getpid()), strconv.Itoa(tid), strconv.Itoa(min(priority, rtkitPriorityMax))).CombinedOutput()
	if err != nil {
		return fmt.Errorf("psalm: real-time priority: not allowed (%v), and rtkit: %w: %s", errno, err, out)
	}
	return nil
}
