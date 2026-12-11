package ui

import (
	"sync"
	"weak"

	"github.com/egoist/mygo/internal/reactive"
)

// What the graph reports while Testers run (a read in a body, a write in
// an owned scope, a Watch reading nothing, a store written outside
// Update, a disposed memo used) belongs to the Tester whose view made
// it: the one whose window's owner is above what ran, else the one whose
// handler, frame or view runs (top), else the last made. Tests that run
// in parallel take turns (TakeTurn) but leave their Testers behind, whose
// views still follow the app's signals: one that runs again as another
// test writes them reports to its own Tester, never to the other test's.

// testerReports are what the graph reported of a Tester's window, each
// as where the app did it, file:line.
type testerReports struct {
	untracked, owned, static, store []string
	// disposed are the disposed memos used (DisposedMemos), each once
	// (disposedSeen).
	disposed     []string
	disposedSeen map[string]bool
}

// testerLogs are the Testers' reports: roots the owners of their
// windows, held weakly, so that a Tester no test keeps goes; last the
// reports of the last Tester made. mu keeps them whole if tests that use
// the graph run at once, which TakeTurn is for.
var testerLogs struct {
	mu    sync.Mutex
	roots []testerRoot
	last  *testerReports
}

// testerRoot is the owner of a Tester's window, and its reports.
type testerRoot struct {
	owner   weak.Pointer[reactive.Owner]
	reports *testerReports
}

// newTesterReports returns the reports of a new Tester, which the graph
// reports to from now on: those of what runs under no Tester's window
// too (last).
func newTesterReports() *testerReports {
	r := &testerReports{}
	testerLogs.mu.Lock()
	testerLogs.last = r
	testerLogs.mu.Unlock()
	return r
}

// watchReports has the reports of what runs under e's owner, the
// window's of a Tester that mounted its view, go to r.
func watchReports(e *engine, r *testerReports) {
	if e.owner == nil {
		return
	}
	l := &testerLogs
	l.mu.Lock()
	defer l.mu.Unlock()
	live := l.roots[:0]
	for _, t := range l.roots {
		if t.owner.Value() != nil {
			live = append(live, t)
		}
	}
	clear(l.roots[len(live):])
	l.roots = append(live, testerRoot{weak.Make(e.owner), r})
}

// reportsOf returns the reports of the Tester that scope, the owner of
// what reported, is under; else of the Tester whose handler, frame or
// view runs; else of the last made. Called with testerLogs.mu held.
func reportsOf(scope *reactive.Owner) *testerReports {
	l := &testerLogs
	for o := scope; o != nil; o = o.Up() {
		for _, t := range l.roots {
			if t.owner.Value() == o {
				return t.reports
			}
		}
	}
	if top != &outside {
		if h, ok := top.e.host.(*testHost); ok && h.reports != nil {
			return h.reports
		}
	}
	return l.last
}

// note adds at to the list of the reports of the Tester scope is under
// (reportsOf) that which picks.
func note(scope *reactive.Owner, at string, which func(r *testerReports) *[]string) {
	l := &testerLogs
	l.mu.Lock()
	defer l.mu.Unlock()
	if r := reportsOf(scope); r != nil {
		p := which(r)
		*p = append(*p, at)
	}
}

// noteDisposed adds s to the disposed memos of the Tester scope is
// under, once.
func noteDisposed(scope *reactive.Owner, s string) {
	l := &testerLogs
	l.mu.Lock()
	defer l.mu.Unlock()
	r := reportsOf(scope)
	if r == nil || r.disposedSeen[s] {
		return
	}
	if r.disposedSeen == nil {
		r.disposedSeen = map[string]bool{}
	}
	r.disposedSeen[s] = true
	r.disposed = append(r.disposed, s)
}

// reported returns a copy of what which picks of t's reports.
func (t *Tester) reported(which func(r *testerReports) []string) []string {
	testerLogs.mu.Lock()
	defer testerLogs.mu.Unlock()
	return append([]string(nil), which(t.h.reports)...)
}
