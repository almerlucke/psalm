package psalm

import (
	"errors"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

// Multicore rendering (Psalm.Parallel): the branches of a patch that have nothing to do with each
// other, like the channel strips of a mixer with their synths, run on several threads before the
// rest of the patch pulls them. The rest (the sums, the effect buses, the master) then finds them
// run already

// Brancher names the branches of a patch that may run at the same time: modules that are pulled
// every buffer. A mixer.Mixer is one (its channel strips); Each makes one of modules
type Brancher interface {
	// Branches returns the branches, in the order they are usually pulled. It is called on the
	// audio thread between two buffers, when the patch changed
	Branches() []Modular
}

type each []Modular

func (e each) Branches() []Modular { return e }

// Each names modules as branches (see Psalm.Parallel)
func Each(modules ...Modular) Brancher { return each(modules) }

// AudioThreadOnly is a module that must run on the audio thread, like a plugin whose host expects
// it there: the branches it is part of are not given to the workers
type AudioThreadOnly interface {
	AudioThreadOnly()
}

// Preparer is a module that sets something up that other branches use too, before its first buffer:
// a mixer strip lines up all the strips of its mixer. Prepare is called on the audio thread before
// the split, for every module that runs in a branch, again each time the patch changed
type Preparer interface {
	Prepare()
}

// Parallel renders branches of the patch on several threads, the audio thread included (at most
// GOMAXPROCS). Without it, and after Parallel with no branches, the audio thread renders all:
//
//	mix := mixer.New(p)
//	// buses, groups, channels
//	p.Parallel(4, mix)
//
// The sound does not depend on the number of threads (1 included). Branches that have a module in
// common (a side chain, a shared LFO), over audio or value connections, run one after another on one
// thread; this is worked out again when the patch changes (Do). Branches on a feedback loop, or with
// an AudioThreadOnly module, stay on the audio thread. A module that reads another without a
// connection (grains listening to a recorder) must be named with it in Together, and modules in
// branches must not draw from a stream they share while running (psalm.Rand, the genny generators):
// Module.Rand is theirs.
//
// Random numbers: a module that takes its stream (Module.Rand) only after this call gets one that
// follows from the order the modules were created in, not from who asked first, so a patch with
// branches may sound different from the same patch without them.
//
// Call it like Do, not from within a Do. A patch within another (NewSub) has no threads of its own,
// it runs within a branch of its host. Close stops the workers
func (p *Psalm) Parallel(threads int, branches ...Brancher) {
	if p.host != nil {
		return
	}
	var par *parallel
	if len(branches) > 0 {
		p.Env().keyed.Store(true)
		par = newParallel(max(1, min(threads, runtime.GOMAXPROCS(0))))
		par.branchers = branches
	}
	p.pool.Store(par)
	p.Do(func() {
		if old := p.par; old != nil {
			old.stop()
			if par != nil {
				par.together = old.together
			}
		}
		p.par = par
	})
}

// Realtime gives the workers of Parallel real-time priority, so that other programs don't make them
// late while the patch plays. Call it after Parallel (again after a new one), like Do: it takes a
// few milliseconds. A priority of 1 to 99, at most that of the audio thread; rtkit, asked when the
// process may not do it itself, grants 20 at most. The error says why a worker stays as it was.
// Linux only.
//
// Not for rendering to a file: the workers would keep others off the processors. With rtkit the
// process gets a limit (RLIMIT_RTTIME): a real-time thread that computes 200ms on end without a
// pause, the audio thread too, gets the process killed
func (p *Psalm) Realtime(priority int) error {
	par := p.pool.Load()
	if par == nil {
		return nil
	}
	par.started.Wait()
	var errs []error
	for _, w := range par.workers {
		if err := realtimeThread(w.tid, max(1, min(priority, 99))); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// Together keeps modules that depend on each other without a connection (a recorder and the grain
// synth listening to it) on one thread, see Parallel. Call it after Parallel, like Do
func (p *Psalm) Together(modules ...Modular) {
	p.Do(func() {
		if p.par != nil {
			p.par.together = append(p.par.together, modules)
		}
	})
}

// job is branches that run one after another
type job struct {
	branches []Modular
	running  bool     // on the thread that runs it
	later    []func() // changes to the patch asked for while running, made on the audio thread after
	cost     int64    // nanoseconds it takes to run, smoothed
}

func (j *job) run() {
	start := time.Now()
	j.running = true
	for _, m := range j.branches {
		m.Run()
	}
	j.running = false
	j.cost += (int64(time.Since(start)) - j.cost) / 8
}

// plan is the jobs of the patch as it is. A plan is never changed, only replaced: a worker coming
// late to an old one finds nothing left to claim
type plan struct {
	jobs  []*job       // in the order of their first branch
	order []*job       // as they are claimed, the longest first
	next  atomic.Int64 // the next job to claim
	done  atomic.Int64 // jobs finished
}

// longestFirst orders the jobs to claim by what they took so far: a long one claimed last would
// keep all waiting. Only between two buffers, when nothing is left to claim
func (pl *plan) longestFirst() {
	o := pl.order
	for i := 1; i < len(o); i++ {
		for k := i; k > 0 && o[k].cost > o[k-1].cost; k-- {
			o[k], o[k-1] = o[k-1], o[k]
		}
	}
}

func (pl *plan) claim() {
	n := int64(len(pl.jobs))
	for {
		i := pl.next.Add(1) - 1
		if i >= n {
			return
		}
		pl.order[i].run()
		pl.done.Add(1)
	}
}

// parallel is the pool of workers and what they run
type parallel struct {
	branchers []Brancher
	together  [][]Modular
	graph     uint64 // Env.graph the plan was made at
	current   atomic.Pointer[plan]
	workers   []*worker
	quit      atomic.Bool
	started   sync.WaitGroup // done when the workers know their threads
}

type worker struct {
	asleep atomic.Bool
	wake   chan struct{}
	tid    int // of its thread
}

func newParallel(threads int) *parallel {
	par := &parallel{workers: make([]*worker, threads-1)}
	for i := range par.workers {
		w := &worker{wake: make(chan struct{}, 1)}
		par.workers[i] = w
		par.started.Add(1)
		go par.work(w)
	}
	return par
}

func (par *parallel) work(w *worker) {
	runtime.LockOSThread() // never unlocked: the thread ends with the worker
	w.tid = threadID()
	par.started.Done()
	for !par.quit.Load() {
		w.asleep.Store(true)
		// look after saying asleep: a plan offered in between is seen here, or wakes us
		if pl := par.current.Load(); (pl == nil || pl.next.Load() >= int64(len(pl.jobs))) && !par.quit.Load() {
			<-w.wake
		}
		w.asleep.Store(false)
		if pl := par.current.Load(); pl != nil {
			pl.claim()
		}
	}
}

func (par *parallel) rouse() {
	for _, w := range par.workers {
		if w.asleep.Load() {
			select {
			case w.wake <- struct{}{}:
			default:
			}
		}
	}
}

func (par *parallel) stop() {
	par.quit.Store(true)
	for _, w := range par.workers {
		select {
		case w.wake <- struct{}{}:
		default:
		}
	}
}

// runBranches runs the branches of the patch ahead of the rest of it
func (p *Psalm) runBranches() {
	par := p.par
	graph := p.Env().graph.Load()
	pl := par.current.Load()
	if p.changed.Swap(false) || pl == nil || graph != par.graph {
		pl = p.newPlan()
		par.graph = graph
		par.current.Store(pl)
	}
	if len(pl.jobs) == 0 {
		return
	}
	for _, in := range p.inputModules { // branches may share them
		in.Run()
	}

	if len(pl.jobs) == 1 || len(par.workers) == 0 {
		for _, j := range pl.jobs {
			j.run()
		}
	} else {
		pl.longestFirst()
		pl.done.Store(0) // before next: from then on jobs are claimed
		pl.next.Store(0)
		par.rouse()
		pl.claim()
		// the others are about done: wait awake, but let them have the processor if it takes long
		for spins := 0; pl.done.Load() < int64(len(pl.jobs)); spins++ {
			if spins > 10000 {
				runtime.Gosched()
			}
		}
	}

	for _, j := range pl.jobs {
		later := j.later
		j.later = nil
		for _, f := range later {
			f()
		}
		if len(later) > 0 {
			p.changed.Store(true)
		}
	}
}

// newPlan puts the branches that have something in common into one job
func (p *Psalm) newPlan() *plan {
	par := p.par
	env := p.Env()
	var branches []Modular
	for _, b := range par.branchers {
		for _, m := range b.Branches() {
			// a module within a patch within this one runs after that patch has ticked, when it runs:
			// not ahead of it. The patch as a whole can be a branch
			if sub, ok := m.(*Psalm); ok && sub.host == p {
				branches = append(branches, m)
			} else if mod := moduleOf(m); mod != nil && mod.env == env {
				branches = append(branches, m)
			}
		}
	}

	// union find over the branches
	parent := make([]int, len(branches))
	for i := range parent {
		parent[i] = i
	}
	find := func(i int) int {
		for parent[i] != i {
			parent[i] = parent[parent[i]]
			i = parent[i]
		}
		return i
	}
	union := func(a, b int) { parent[find(a)] = find(b) }

	owner := map[*Module]int{}
	shared := map[*Module]bool{}
	for _, in := range p.inputModules { // run before the split
		shared[in.base()] = true
	}
	var onAudioThread []int
	type send struct {
		to     Modular
		branch int
	}
	var sends []send // the value connections out of the branches
	var walk func(m Modular, i int)
	walk = func(m Modular, i int) {
		b := moduleOf(m)
		if b == nil || shared[b] {
			return
		}
		if j, ok := owner[b]; ok {
			union(i, j)
			return
		}
		owner[b] = i
		if pr, ok := m.(Preparer); ok { // nothing runs in a branch yet
			pr.Prepare()
		}
		if _, ok := m.(AudioThreadOnly); ok {
			onAudioThread = append(onAudioThread, i)
		}
		for _, in := range m.Inputs() {
			for _, c := range in.Connections {
				walk(c.Module, i)
			}
		}
		for _, conns := range b.valueOutputs {
			for _, c := range conns {
				sends = append(sends, send{c.Module, i})
			}
		}
		if sub, ok := m.(interface{ patch() *Patch }); ok {
			patch := sub.patch()
			for _, out := range patch.outputModules {
				walk(out, i)
			}
			for _, inner := range patch.modules {
				walk(inner, i)
			}
		}
	}
	for i, m := range branches {
		walk(m, i)
	}

	for _, set := range par.together {
		first := -1
		for _, m := range set {
			if b := moduleOf(m); b != nil {
				if i, ok := owner[b]; ok {
					first = i
					break
				}
			}
		}
		if first < 0 {
			continue
		}
		for _, m := range set {
			walk(m, first)
		}
	}

	// a value sent changes the module receiving, and what that sends on: branches reaching the same
	// one share a job. What a receiver hears doesn't count, unless it runs in a branch itself
	reached := map[*Module]int{}
	for k := 0; k < len(sends); k++ { // grows while we go
		to, i := sends[k].to, sends[k].branch
		b := moduleOf(to)
		if b == nil {
			continue
		}
		if j, ok := owner[b]; ok {
			union(i, j)
			continue // its own sends are in the list
		}
		if j, ok := reached[b]; ok {
			union(i, j)
			continue
		}
		reached[b] = i
		if _, ok := to.(AudioThreadOnly); ok {
			onAudioThread = append(onAudioThread, i)
		}
		follow := func(from *Module) {
			for _, conns := range from.valueOutputs {
				for _, c := range conns {
					sends = append(sends, send{c.Module, i})
				}
			}
		}
		follow(b)
		if out, ok := to.(*internalOutputModule); ok { // sends on as its patch
			follow(moduleOf(out.p))
		}
		if sub, ok := to.(interface{ patch() *Patch }); ok { // sends on within
			for _, in := range sub.patch().inputModules {
				follow(in.base())
			}
		}
	}

	// a branch in a feedback loop stays on the audio thread: its loop is a delay of a buffer wherever
	// the pulling starts, but the modules of a loop pull each other, so splitting it off has nothing to gain
	for i, m := range branches {
		if pullsItself(m) {
			onAudioThread = append(onAudioThread, i)
		}
	}
	excluded := map[int]bool{}
	for _, i := range onAudioThread {
		excluded[find(i)] = true
	}

	pl := &plan{}
	jobs := map[int]*job{}
	for i, m := range branches {
		root := find(i)
		if excluded[root] {
			continue
		}
		j := jobs[root]
		if j == nil {
			j = &job{}
			jobs[root] = j
			pl.jobs = append(pl.jobs, j)
		}
		j.branches = append(j.branches, m)
	}
	for b, i := range owner {
		if old := b.job; old != nil {
			if j := jobs[find(i)]; j != nil {
				j.cost = max(j.cost, old.cost) // a first guess
			}
		}
		b.job = jobs[find(i)]
	}
	pl.order = append(pl.order, pl.jobs...)
	pl.next.Store(int64(len(pl.jobs))) // nothing to claim before it is offered
	return pl
}

// pullsItself tells whether a module is upstream of itself
func pullsItself(start Modular) bool {
	seen := map[*Module]bool{}
	self := moduleOf(start)
	var up func(m Modular) bool
	up = func(m Modular) bool {
		for _, in := range m.Inputs() {
			for _, c := range in.Connections {
				b := moduleOf(c.Module)
				if b == self {
					return true
				}
				if b == nil || seen[b] {
					continue
				}
				seen[b] = true
				if up(c.Module) {
					return true
				}
			}
		}
		return false
	}
	return up(start)
}

// ParallelJobs returns the number of jobs the branches of the patch make, 0 before the first
// buffer and without Parallel: how much can run at the same time. Read it on the audio thread
func (p *Psalm) ParallelJobs() int {
	if p.par == nil {
		return 0
	}
	if pl := p.par.current.Load(); pl != nil {
		return len(pl.jobs)
	}
	return 0
}
