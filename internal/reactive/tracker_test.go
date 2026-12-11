package reactive

import "testing"

// A Tracker is told once of a change to what its last run read, without
// running anything, and follows what its next run reads instead. A read
// not ready gives the value as it stands, stopping nothing, and is
// followed as it lands. Disposed, it is told of nothing.
func TestTracker(t *testing.T) {
	a, b := NewSignal(1), NewSignal(10)
	told := 0
	tr := NewTracker(func() { told++ })
	run := func(read func()) {
		defer tr.End(tr.Begin())
		read()
	}
	run(func() { a.Get() })
	a.Set(2)
	a.Set(3)
	if told != 2 {
		t.Fatalf("told %d times of two changes, want 2", told)
	}
	b.Set(11)
	if told != 2 {
		t.Fatalf("told of what it did not read: %d", told)
	}
	// The next run reads b alone: a goes.
	run(func() { b.Get() })
	a.Set(4)
	b.Set(12)
	if told != 3 {
		t.Fatalf("after reading b alone: told %d times, want 3", told)
	}
	if Tracking() {
		t.Fatal("a run left its tracker tracking")
	}

	x := NewAsync[int]()
	m := NewMemo(func() int { return x.Get() + 1 })
	ran := false
	run(func() { x.Get(); m.Get(); ran = true })
	if !ran {
		t.Fatal("a read not ready stopped the run")
	}
	x.Resolve(5)
	// At least once: its status and its value may tell it apart.
	if told < 4 {
		t.Fatalf("the value landing: told %d times, want 4 or more", told)
	}
	landed := told

	tr.Dispose()
	run(func() { a.Get() })
	a.Set(5)
	if told != landed {
		t.Errorf("disposed, it was told: %d", told)
	}
}

// A write in a tracker's run is reported, as one in a memo is.
func TestTrackerReportsWrites(t *testing.T) {
	writes := 0
	WriteInOwnedScope = func() { writes++ }
	defer func() { WriteInOwnedScope = nil }()
	tr := NewTracker(func() {})
	defer tr.Dispose()
	func() {
		defer tr.End(tr.Begin())
		NewSignal(0).Set(1)
	}()
	if writes != 1 {
		t.Errorf("%d writes reported, want 1", writes)
	}
}
