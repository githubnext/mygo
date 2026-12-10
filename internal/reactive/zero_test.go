package reactive

import "testing"

// Reads of a zero Store or Signal write nothing to it, so that a model's
// zero values read before the UI's first write race with nothing: only
// the first write (or Field) readies them, on the UI's goroutine.
func TestZeroValuesReadWriteNothing(t *testing.T) {
	var st Store[[]int]
	var sig Signal[int]
	root := NewRoot()
	defer root.Dispose()
	root.Run(func() {
		m := st.Select(func(l *[]int) int { return len(*l) })
		NewEffect(func() { _ = st.Get(); _ = sig.Get(); _ = m.Get() })
		_, _ = st.Peek(), sig.Peek()
	})
	if st.kind != nil || sig.equal != nil {
		t.Fatalf("reads readied the zero values: kind %v, equal set %v", st.kind, sig.equal != nil)
	}
	st.Update(func(l *[]int) { *l = append(*l, 1) })
	sig.Set(1)
	if st.kind == nil || sig.equal == nil {
		t.Fatal("the first writes did not ready the zero values")
	}
}

// A signal of NewSignalFunc with a nil equal wakes on every Set, even of
// the same value.
func TestSignalFuncNilEqualWakes(t *testing.T) {
	s := NewSignalFunc(1, nil)
	runs := 0
	root := NewRoot()
	defer root.Dispose()
	root.Run(func() { NewEffect(func() { s.Get(); runs++ }) })
	s.Set(1)
	s.Set(1)
	if runs != 3 {
		t.Errorf("%d runs, want 3", runs)
	}
}
