package ui

import (
	"slices"
	"strings"
	"testing"
)

// sharedPage is what a view of an app's model reads beside the window:
// a signal the app keeps, which the Testers of two tests both follow.
type sharedPage struct {
	page  Signal[int]
	count Signal[int]
	todos *Store[todoModel]
}

// newSharedPage returns a page whose store holds two todos.
func newSharedPage() *sharedPage { return &sharedPage{todos: newStoreTodos(2).st} }

// leakyView reads, writes and makes, as page changes, what a Tester
// reports: a read in a body (DynamicOn), a write in an effect, a Watch
// reading nothing, a store written outside Update, and a remake.
func leakyView(m *sharedPage) func() {
	return func() {
		DynamicOn(m.page.Get, func(page int) {
			if page == 0 {
				return
			}
			_ = m.count.Get() // in the body: read once
			Watch(func() int { return 1 }, func(int, int) {})
		})
		Effect(func() {
			if m.page.Get() == 0 {
				return
			}
			m.count.Set(m.page.Peek())              // in an effect
			m.todos.Peek().Todos[0].Title = "stray" // through the slice Peek handed out
			m.todos.Update(func(p *todoModel) { p.Filter = "x" })
		})
		todos := m.todos.Field(func(p *todoModel) *[]storeTodo { return &p.Todos })
		ForStore(todos, todoID, func(t *Store[storeTodo]) {
			Text(t.Select(func(t *storeTodo) string { return t.Title }))
		})
	}
}

// reportedBy returns what tt reported, each kind tagged.
func reportedBy(tt *Tester) []string {
	var out []string
	for _, k := range []struct {
		kind string
		at   []string
	}{{"untracked", tt.Untracked()}, {"owned", tt.OwnedWrites()}, {"static", tt.StaticEffects()}, {"store", tt.StoreWrites()}} {
		for _, at := range k.at {
			out = append(out, k.kind+" "+at)
		}
	}
	return out
}

// Two tests that run in parallel, in turn (TakeTurn), each with a
// Tester: the first's view follows a signal the second writes, and runs
// again in the second's frame. What it reports then is the first
// Tester's, whose graph made it, never the second's, which did nothing
// wrong.
func TestTesterReportsAreItsOwn(t *testing.T) {
	m := newSharedPage()
	first := make(chan *Tester, 1)
	t.Run("pair", func(t *testing.T) {
		t.Run("first", func(t *testing.T) {
			t.Parallel()
			TakeTurn(t)
			tt := NewTester(leakyView(m), 100, 40)
			if r := reportedBy(tt); len(r) != 0 {
				t.Errorf("before the page changes it reports %q", r)
			}
			// Left open, as most tests leave theirs.
			first <- tt
		})
		t.Run("second", func(t *testing.T) {
			t.Parallel()
			a := <-first
			first <- a
			TakeTurn(t)
			tt := NewTester(func() { Text(func() string { return "clean" }) }, 100, 40)
			tt.e.handle(func() { m.page.Set(1) })
			tt.Frame()
			if r := reportedBy(tt); len(r) != 0 {
				t.Errorf("the second Tester reports what the first's view did: %q", r)
			}
			if r := tt.Remakes(); len(r) != 0 {
				t.Errorf("the second Tester counts the first's remakes: %+v", r)
			}
		})
	})
	a := <-first
	got := reportedBy(a)
	a.Frame() // which lays out what its DynamicOn made anew
	// Remakes are counted only with the inspector built (not in
	// mygo_noinspector builds, where Remakes is nil).
	if r := a.Remakes(); inspectorBuilt && (len(r) != 2 || r[1].Cause != RemakeKey) {
		t.Errorf("the first Tester's remakes: %+v", r)
	}
	for _, kind := range []string{"untracked", "owned", "static", "store"} {
		if !slices.ContainsFunc(got, func(s string) bool {
			return strings.HasPrefix(s, kind+" ") && strings.Contains(s, "tester_reports_test.go:")
		}) {
			t.Errorf("the first Tester has no %s report of its view: %q", kind, got)
		}
	}
}

// A Tester's own reports stay its own when another Tester is made after
// it and runs frames.
func TestTesterReportsOutliveTheNext(t *testing.T) {
	m := newSharedPage()
	tt := NewTester(leakyView(m), 100, 40)
	tt.e.handle(func() { m.page.Set(1) })
	tt.Frame()
	n := len(tt.OwnedWrites())
	if n == 0 || len(tt.Untracked()) == 0 {
		t.Fatalf("the view's write and read are not reported: %q", reportedBy(tt))
	}
	other := NewTester(func() { Text("other") }, 100, 40)
	other.Frame()
	if r := reportedBy(other); len(r) != 0 {
		t.Errorf("the next Tester reports %q", r)
	}
	if len(tt.OwnedWrites()) != n {
		t.Errorf("the first Tester's writes went from %d to %d", n, len(tt.OwnedWrites()))
	}
}
