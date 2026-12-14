package psalm

import (
	"runtime"
	"syscall"
	"testing"
)

// the workers get a real-time policy, where the system grants it
func TestParallelRealtime(t *testing.T) {
	runtime.GOMAXPROCS(max(4, runtime.GOMAXPROCS(0)))
	p := New(nil)
	defer p.Close()
	if err := p.Realtime(10); err != nil {
		t.Fatal("without Parallel there is nothing to do:", err)
	}
	p.Parallel(4, Each(p.NewSub()))
	if err := p.Realtime(10); err != nil {
		t.Skip(err)
	}
	par := p.pool.Load()
	if len(par.workers) != 3 {
		t.Fatalf("%d workers", len(par.workers))
	}
	for _, w := range par.workers {
		policy, _, errno := syscall.Syscall(syscall.SYS_SCHED_GETSCHEDULER, uintptr(w.tid), 0, 0)
		if errno != 0 || policy&^schedResetOnFork == 0 {
			t.Fatalf("thread %d: policy %d %v", w.tid, policy, errno)
		}
	}
}
