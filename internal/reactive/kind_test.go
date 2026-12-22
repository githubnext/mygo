package reactive

import (
	"math"
	"reflect"
	"testing"
	"time"
	"unsafe"
)

type kindInner struct {
	F float64
	S string
}

type kindFlat struct {
	A    int8
	B    bool
	C    int64
	_    int32
	D    uint16
	E    [2]kindInner
	F, G int32
	H    string
	I    complex64
}

type kindPlain struct {
	A int8
	B int64
	C [3]float32
}

// A flat type's values compare by address as == compares them, whatever is
// in the padding and the blank fields, and a copy is equal and apart.
func TestKindComparesAndCopiesAsGo(t *testing.T) {
	base := kindFlat{A: 1, B: true, C: 2, D: 3, E: [2]kindInner{{1, "a"}, {2, "b"}}, F: 4, G: 5, H: "h", I: 6}
	vs := []kindFlat{base, base}
	for _, change := range []func(*kindFlat){
		func(v *kindFlat) { v.A++ }, func(v *kindFlat) { v.B = false }, func(v *kindFlat) { v.C-- }, func(v *kindFlat) { v.D++ },
		func(v *kindFlat) { v.E[0].F++ }, func(v *kindFlat) { v.E[1].S = "c" }, func(v *kindFlat) { v.E[1].F = math.NaN() },
		func(v *kindFlat) { v.F++ }, func(v *kindFlat) { v.G++ }, func(v *kindFlat) { v.H = "hh" }, func(v *kindFlat) { v.I++ },
	} {
		v := base
		change(&v)
		vs = append(vs, v)
	}
	// Other bytes where == does not look: the padding after A and B, and
	// the blank field.
	dirty := base
	for _, off := range []uintptr{2, unsafe.Offsetof(dirty.D) - 1} {
		*(*byte)(unsafe.Add(unsafe.Pointer(&dirty), off)) = 0xff
	}
	vs = append(vs, dirty)
	k := KindOf[kindFlat]()
	for i := range vs {
		for j := range vs {
			if got, want := k.same(unsafe.Pointer(&vs[i]), unsafe.Pointer(&vs[j])), vs[i] == vs[j]; got != want {
				t.Errorf("%d and %d: same says %v, == says %v", i, j, got, want)
			}
		}
	}
	checkCopy(t, base)
	checkCopy(t, kindPlain{1, 2, [3]float32{3, 4, 5}})
	checkCopy(t, "text")
	checkCopy(t, 7)
	checkCopy(t, &base)
	checkCopy(t, any(3))
	checkCopy(t, [0]int{})
	checkCopy(t, [300]string{1: "a", 299: "b"})
	long := KindOf[[300]string]()
	if x, y := [300]string{299: "a"}, [300]string{299: "b"}; long.same(unsafe.Pointer(&x), unsafe.Pointer(&y)) || !long.same(unsafe.Pointer(&x), unsafe.Pointer(&x)) {
		t.Error("a long array compares other than as == does")
	}
	checkCopy(t, struct{}{})
}

func checkCopy[T comparable](t *testing.T, v T) {
	t.Helper()
	var to [3]T
	KindOf[T]().copyTo(unsafe.Pointer(&to[1]), unsafe.Pointer(&v))
	if to != [3]T{1: v} {
		t.Errorf("a copy of %#v gave %#v", v, to)
	}
}

type kindFold struct{ s string }

func (a kindFold) Equal(b kindFold) bool { return len(a.s) == len(b.s) }

type kindFoldPtr struct{ s string }

func (a *kindFoldPtr) Equal(b *kindFoldPtr) bool { return a == b || a != nil && b != nil && a.s == b.s }

type kindOther struct{ s string }

func (a kindOther) Equal(b string) bool { return a.s == b }

// A zero Store, which knows its type only by reflection, compares by the
// type's Equal as one made with NewStore does.
func TestKindEqualByReflection(t *testing.T) {
	checkEqual(t, true, kindFold{"a"}, kindFold{"b"}, kindFold{"cc"})
	checkEqual(t, true, &kindFoldPtr{"a"}, &kindFoldPtr{"a"}, nil)
	checkEqual(t, true, time.Unix(1, 0), time.Unix(1, 0).UTC(), time.Unix(2, 0))
	checkEqual(t, false, kindOther{"a"}, kindOther{"a"}, kindOther{"b"})
	checkEqual(t, false, any(kindFold{"a"}), any(kindFold{"a"}), any(1))
	checkEqual(t, false, []int{1}, []int{1}, []int{2})
}

func checkEqual[T any](t *testing.T, has bool, a, same, other T) {
	t.Helper()
	typed, reflected := equalMethod[T](), equalMethodOf(reflect.TypeFor[T]())
	if (typed != nil) != has || (reflected != nil) != has {
		t.Fatalf("%T: found an Equal: typed %v, by reflection %v, want %v", a, typed != nil, reflected != nil, has)
	}
	if !has {
		return
	}
	for _, eq := range []func(a, b unsafe.Pointer) bool{typed, reflected} {
		if !eq(unsafe.Pointer(&a), unsafe.Pointer(&same)) || eq(unsafe.Pointer(&a), unsafe.Pointer(&other)) {
			t.Errorf("%T: Equal by address differs from Equal", a)
		}
	}
	var zero struct{ st Store[T] }
	zero.st.Set(a)
	runs := 0
	root := NewRoot()
	defer root.Dispose()
	root.Run(func() { NewEffect(func() { zero.st.Get(); runs++ }) })
	zero.st.Set(same)
	zero.st.Set(other)
	if runs != 2 {
		t.Errorf("%T: a zero Store woke its reader %d times, want 2", a, runs)
	}
	if made := NewStore(a); made.core.kind.reflected {
		t.Errorf("%T: NewStore compares by reflection", a)
	}
}

// A zero Signal compares with == where its values compare, and wakes on
// every Set where they do not.
func TestZeroSignalCompares(t *testing.T) {
	check := func(name string, want int, get func(), sets ...func()) {
		runs := 0
		root := NewRoot()
		defer root.Dispose()
		root.Run(func() { NewEffect(func() { get(); runs++ }) })
		for _, set := range sets {
			set()
		}
		if runs != want {
			t.Errorf("%s: %d runs, want %d", name, runs, want)
		}
	}
	var n Signal[int]
	check("int", 2, func() { n.Get() }, func() { n.Set(0) }, func() { n.Set(1) }, func() { n.Set(1) })
	var l Signal[[]int]
	check("slice", 3, func() { l.Get() }, func() { l.Set(nil) }, func() { l.Set(nil) })
	var a Signal[any]
	check("any", 3, func() { a.Get() }, func() { a.Set(nil) }, func() { a.Set(1) }, func() { a.Set(1) }, func() { a.Set("1") })
	var e Signal[error]
	check("error", 1, func() { e.Get() }, func() { e.Set(nil) })
}
