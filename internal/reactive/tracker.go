package reactive

// Tracker follows what code outside the graph read the last time it ran,
// and is told once when any of it changes, without running the code
// again: what an element's Draw reads as it paints, which is painted
// again then, and only painted. Begin and End bracket a run; the reads
// between them are the tracker's, and replace those of its last run.
//
// A read in a run gives the value as it stands, as a read outside the
// graph does: one not ready or failed does not stop the run, as it would
// a memo or an effect, and the tracker hears when it changes. A write in
// a run is reported, as a memo's is (WriteInOwnedScope).
type Tracker struct {
	n       node
	changed func()
}

// NewTracker returns a tracker calling changed, in a flush, when what its
// last run read changes: once, until the next run. It belongs to no
// owner, as what it follows for lives outside the graph: Dispose it as
// that goes.
func NewTracker(changed func()) *Tracker {
	t := &Tracker{changed: changed}
	t.n = node{kind: kindEffect}
	t.n.self = t
	return t
}

// compute tells the tracker's changed, as an effect of what it read: its
// links stay, for the next change to mark it again until a run reads
// anew.
func (t *Tracker) compute() bool {
	t.n.flags &^= dirty
	t.changed()
	return true
}

// TrackerRun is what Begin hands End.
type TrackerRun struct{ s saved }

// Begin starts a run: what is read until End is the tracker's. Call End
// with what it returns, deferred, as a run that panics must end too:
//
//	defer t.End(t.Begin())
func (t *Tracker) Begin() TrackerRun {
	s := begin(&t.n)
	// Its run owns nothing, as code outside the graph does not: what it
	// makes belongs to the owner around it, if any.
	rt.owner, rt.ownerNode = s.owner, s.ownerNode
	return TrackerRun{s}
}

// End ends the run Begin started, keeping the reads it made.
func (t *Tracker) End(r TrackerRun) {
	end(&t.n, r.s, true)
}

// Dispose stops the tracker: it is told of nothing more.
func (t *Tracker) Dispose() { disposeNode(&t.n) }

// painting reports whether the reader running is a Tracker, whose reads
// give the value as it stands.
func painting() bool {
	_, ok := rt.observer.self.(*Tracker)
	return ok
}
