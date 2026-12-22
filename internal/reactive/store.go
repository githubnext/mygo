package reactive

import (
	"reflect"
	"sync"
	"time"
	"unsafe"
)

// Store holds a plain Go value, a struct, a slice of records or a
// server's reply, that readers follow part by part, as Solid 2's stores:
// a store is a tree of nodes, the root and the parts of its value that
// readers asked for (Field, and the rows of ui.ForStore), and each node has a
// version of its own. Update changes the value in place, as a draft, and
// then diffs what changed against the nodes: a node whose part is
// unchanged wakes nothing, however many read it. Views are never diffed:
// the data is.
//
// Go has no proxies to see which field a read touches, so the nodes are
// the parts readers name, and Select derives a value from one with a memo
// whose equality cuts off the rest. How a node tells that its part
// changed depends on its type (see StoreKind): by == for values that hold
// nothing shared (flat), by == of the value pointed to for a pointer to
// one, and otherwise on every Update that reaches it, its Selects
// cutting off. A type with an Equal method, func (T) Equal(T) bool, is
// compared with it, against a shallow copy of the value last told.
//
// The zero Store is ready to use, holding the zero value, as a field of a
// struct the app keeps by pointer, as a sync.Mutex is: reads of it write
// nothing, and its first Update or Field, on the UI's goroutine as every
// write is, finds how its type compares. Readers and parts link to its
// address, so it must not be copied once used (go vet reports a copy).
//
// A package that only mentions a Store[T], as in a struct it uses, compiles
// every method of it, so its methods are the public ones and no more, and
// what they do is in core, which knows no T.
type Store[T any] struct {
	_    noCopy
	core storeCore
	// value is a root's value, or the item of a row of ui.ForStore over a
	// plain list, or a part that went (detach), frozen.
	value T
	// snap is the value last told, for flat types, pointers to them and
	// types with an Equal method.
	snap T
	// same tells an item from the last, for items of a deep type.
	same func(a, b T) bool
}

// storeCore is a Store without its type: a node of the tree, which reads,
// compares and copies the value by its address, as its kind says.
type storeCore struct {
	n node
	// kind, value and snap are nil only in a zero Store not yet written
	// (ready); value and snap are where the Store's own are.
	kind        *StoreKind
	value, snap unsafe.Pointer
	// at returns where a part of another store's value is now; nil for
	// what holds its value.
	at func() unsafe.Pointer
	// buf holds a copy of what a pointer pointed to when last told.
	buf unsafe.Pointer

	parent storeParent
	kids   []storeKid
	// slot is the node's index in its parent's kids.
	slot  int
	flags storeFlags
	// moved, for a row's node, is told after its own Update changed
	// it, for ui.ForStore to check its key.
	moved func()
}

type storeFlags uint8

const (
	// storeGone says the part went: its row was removed. Reads give
	// its last value, and Update does nothing.
	storeGone storeFlags = 1 << iota
	// storeReadOnly says the node is an item of ui.ForStore over a list that
	// is not a store: what changes it is the list.
	storeReadOnly
	// storeTold says snap holds a value.
	storeTold
)

// storeKid is a node under another, diffed as an Update reaches it: a
// Field, or ui.ForStore's rows over a store of a slice.
type storeKid interface {
	// diff compares the part with what it last told, tells its readers
	// if it changed, and reports whether it did.
	diff() bool
	// span returns where the part is now, as addresses.
	span() (lo, hi uintptr)
	// stale reports whether the part changed with no Update.
	stale() bool
	// reaches reports whether the part holds pointers, slices or maps,
	// through which it reaches memory outside its span.
	reaches() bool
	// slotOf and setSlot are the kid's index in its parent's kids.
	slotOf() int
	setSlot(i int)
}

// storeParent is what a node tells when its own Update changed it: lo
// and hi are where it is, and deep says the write may have reached
// further, through pointers.
type storeParent interface {
	touched(from storeKid, lo, hi uintptr, deep bool)
}

// StoreWrittenOutside, when set, is called when Update finds that a part
// of the store that something reads changed since the last Update: it was
// written outside Update, through a pointer or a slice a read handed
// out, and nothing was told. ui sets it in development builds and Tester.
var StoreWrittenOutside func()

// NewStore returns a store holding v. A zero Store holds the zero value.
func NewStore[T any](v T) *Store[T] {
	s := &Store[T]{value: v}
	s.core.init(KindOf[T](), unsafe.Pointer(&s.value), unsafe.Pointer(&s.snap))
	return s
}

// NewItem returns the store of a row of ui.ForStore over a list that is not a
// store: read-only, changed by SetItem as the list changes. same tells
// an item from the last when its type is deep.
func NewItem[T any](v T, kind *StoreKind, same func(a, b T) bool) *Store[T] {
	s := &Store[T]{value: v, same: same}
	s.core.flags = storeReadOnly
	s.core.init(kind, unsafe.Pointer(&s.value), unsafe.Pointer(&s.snap))
	return s
}

// SetItem gives an item's store its new value, waking its readers if it
// changed. The store takes v even when its Equal says it did not, waking
// nothing: reads give the item as it is.
func SetItem[T any](s *Store[T], v T) {
	defer settle()
	if s.core.kind.deep() {
		if s.same(s.value, v) {
			return
		}
		s.value = v
		s.core.bump()
		s.core.diffKids()
		return
	}
	s.value = v
	s.core.diff()
}

// settle runs what writes outside a batch, a flush or a computation woke,
// as a signal's Set does.
func settle() {
	if rt.batch == 0 && rt.computing == 0 && !rt.flushing {
		flush()
	}
}

// NewElement returns the node of a row of ui.ForStore over a store of a slice:
// at returns where its item, a T, is, moved is told when its own Update
// changed it, and view, which AddView returned, is its parent.
func NewElement[T any](view *View, at func() unsafe.Pointer, kind *StoreKind, moved func()) *Store[T] {
	s := &Store[T]{}
	s.core.at, s.core.parent, s.core.moved = at, view, moved
	s.core.init(kind, unsafe.Pointer(&s.value), unsafe.Pointer(&s.snap))
	return s
}

// Diff diffs s, a row's node, against its item now, and reports whether
// it changed. What it wakes runs as the Update or flush it is called in
// ends.
func Diff[T any](s *Store[T]) bool { return s.core.diff() }

// DiffAt is Diff with p, where the item is now: for ui.ForStore, which has
// it at hand.
func DiffAt[T any](s *Store[T], p *T) bool { return s.core.diffAt(unsafe.Pointer(p)) }

// Stale reports whether s, a row's node, changed with no Update.
func Stale[T any](s *Store[T]) bool { return s.core.stale() }

// Detach freezes s, a row's node whose row went, with last as its value:
// reads give it, and Update does nothing.
func Detach[T any](s *Store[T], last T) {
	s.value = last
	s.core.at = nil
	s.core.flags |= storeGone
}

// Attach brings back s, a row's node detached as its row went, which
// came back: at returns where its item is again.
func Attach[T any](s *Store[T], at func() unsafe.Pointer) {
	s.core.at = at
	s.core.flags &^= storeGone
	s.core.diff()
	settle()
}

// Get returns the value, and subscribes the memo or effect running to the
// node: it runs again as the part changes.
func (s *Store[T]) Get() T {
	track(&s.core.n)
	p := unsafe.Pointer(&s.value)
	if s.core.at != nil {
		p = s.core.part()
	}
	return *(*T)(p)
}

// Peek returns the value without subscribing anything.
func (s *Store[T]) Peek() T {
	p := unsafe.Pointer(&s.value)
	if s.core.at != nil {
		p = s.core.part()
	}
	return *(*T)(p)
}

// Update changes the value with fn, which edits it in place as a draft,
// and then wakes the readers of the parts that changed, once, as a
// handler's writes do. Writes belong in handlers and in a watch's apply,
// as a signal's; one in a view's body, a memo or an effect is reported.
// An Update of a row whose row went does nothing.
func (s *Store[T]) Update(fn func(v *T)) {
	if p := s.core.begin(&s.value, unsafe.Pointer(&s.snap)); p != nil {
		defer endBatch()
		fn((*T)(p))
		s.core.wrote()
	}
}

// Set replaces the value, as an Update assigning it.
func (s *Store[T]) Set(v T) {
	if p := s.core.begin(&s.value, unsafe.Pointer(&s.snap)); p != nil {
		defer endBatch()
		*(*T)(p) = v
		s.core.wrote()
	}
}

// Field returns the node of a part of the value, where fn finds it: a
// field, an element, or what a pointer in it points to. Readers of the
// part follow it alone, and its Update changes it in the store. fn runs
// again as the store changes, so that it finds the part where it is then;
// it must only find it. The node lasts as long as the component, branch
// or row making it.
func (s *Store[T]) Field[E any](fn func(v *T) *E) *Store[E] {
	s.core.ready(&s.value, unsafe.Pointer(&s.snap))
	f := &Store[E]{}
	f.core.at = func() unsafe.Pointer { return unsafe.Pointer(fn((*T)(s.core.ptr(s.core.value)))) }
	f.core.parent = &s.core
	f.core.init(KindOf[E](), unsafe.Pointer(&f.value), unsafe.Pointer(&f.snap))
	s.core.keep(&f.core)
	return f
}

// Select returns a memo of what fn derives from the value, which wakes
// its readers only when it changes (==): a label of a row, a count of a
// list. It computes again as the node changes, and lasts as long as the
// component, branch or row making it.
func (s *Store[T]) Select[V comparable](fn func(v *T) V) *Memo[V] {
	return NewMemo(func() V {
		track(&s.core.n)
		return fn((*T)(s.core.ptr(unsafe.Pointer(&s.value))))
	})
}

// SelectFunc is Select for values == does not compare: equal tells them
// unchanged, and with a nil equal every change wakes the readers.
func (s *Store[T]) SelectFunc[V any](fn func(v *T) V, equal func(a, b V) bool) *Memo[V] {
	return NewMemoFunc(func() V {
		track(&s.core.n)
		return fn((*T)(s.core.ptr(unsafe.Pointer(&s.value))))
	}, equal)
}

// init readies a node of a type of kind kind, whose Store has its own
// value and snap at the addresses given.
func (s *storeCore) init(kind *StoreKind, value, snap unsafe.Pointer) {
	s.n.kind = kindSignal
	s.kind, s.value, s.snap = kind, value, snap
	s.remember()
}

// ready readies a zero Store for a write or a part: it finds how its
// type compares, and takes its value, the zero value, as told. Reads
// need nothing of it, and write nothing. value is a pointer to the
// Store's own value, and tells its type.
func (s *storeCore) ready(value any, snap unsafe.Pointer) {
	if s.kind == nil {
		s.readyZero(value, snap)
	}
}

func (s *storeCore) readyZero(value any, snap unsafe.Pointer) {
	v := reflect.ValueOf(value)
	s.kind, s.value, s.snap = kindOf(v.Type().Elem(), nil), v.UnsafePointer(), snap
	s.remember()
}

// ptr returns where the value is now, own for what holds its value.
func (s *storeCore) ptr(own unsafe.Pointer) unsafe.Pointer {
	if s.at == nil {
		return own
	}
	return s.part()
}

// part returns where the value of a part is now. A part not there, a nil
// pointer a Field found, reads as the zero value.
func (s *storeCore) part() unsafe.Pointer {
	if p := s.at(); p != nil {
		return p
	}
	return reflect.New(s.kind.typ).UnsafePointer()
}

// begin starts an Update, a batch that endBatch ends, and returns where the
// value is now; nil, with no batch, for a row whose row went.
func (s *storeCore) begin(value any, snap unsafe.Pointer) unsafe.Pointer {
	if inOwned() {
		checkWrite(&s.n)
	}
	if s.flags&storeGone != 0 {
		return nil
	}
	if s.flags&storeReadOnly != 0 {
		panic("ui: Update of the item of a ForStore over a list that is not a store: change the list")
	}
	s.ready(value, snap)
	if StoreWrittenOutside != nil && s.stale() {
		StoreWrittenOutside()
	}
	p := s.ptr(s.value)
	rt.batch++
	return p
}

// wrote tells of what an Update wrote.
func (s *storeCore) wrote() {
	// Equal can ignore a change visible to a parent, another
	// field or the key of a row. Let each compare for itself.
	if !s.diff() && s.kind.eq == nil {
		return
	}
	if s.moved != nil {
		s.moved()
	}
	if s.parent != nil {
		lo, hi := s.span()
		s.parent.touched(s, lo, hi, s.kind.wide())
	}
}

// bump wakes the node's readers.
func (s *storeCore) bump() {
	s.n.version++
	rt.epoch++
	for l := s.n.subs; l != nil; l = l.nextSub {
		mark(l.obs)
	}
}

// remember records the value as told.
func (s *storeCore) remember() { s.rememberAt(s.ptr(s.value)) }

// rememberAt records *p, the value now, as told.
func (s *storeCore) rememberAt(p unsafe.Pointer) {
	if s.kind.eq != nil {
		s.kind.copyTo(s.snap, p)
		s.flags |= storeTold
		return
	}
	if s.kind.deep() {
		return
	}
	s.kind.copyTo(s.snap, p)
	if s.kind.elem != nil {
		s.copyElem(p)
	}
	s.flags |= storeTold
}

// differs reports whether the value differs from what was told last.
func (s *storeCore) differs() bool { return s.differsAt(s.ptr(s.value)) }

// differsAt reports whether *p, the value now, differs from what was told
// last.
func (s *storeCore) differsAt(p unsafe.Pointer) bool {
	if s.kind.deep() || s.flags&storeTold == 0 {
		return true
	}
	if s.kind.eq != nil {
		return !s.kind.eq(p, s.snap)
	}
	if s.kind.elem == nil {
		return !s.kind.same(p, s.snap)
	}
	// A pointer to a flat value: the pointer, or what it points to.
	q := *(*unsafe.Pointer)(p)
	if q != *(*unsafe.Pointer)(s.snap) {
		return true
	}
	if q == nil {
		return false
	}
	return !s.kind.elemEqual(q, s.buf)
}

// copyElem copies what *p, a pointer, points to into buf.
func (s *storeCore) copyElem(p unsafe.Pointer) {
	q := *(*unsafe.Pointer)(p)
	if q == nil {
		return
	}
	if s.buf == nil {
		s.buf = reflect.New(s.kind.elem).UnsafePointer()
	}
	s.kind.elemCopy(s.buf, q)
}

// diff tells the node's readers if its value changed, and diffs its kids:
// those of a flat value only when it changed, as they are parts of it.
func (s *storeCore) diff() bool { return s.diffAt(s.ptr(s.value)) }

// diffAt is diff with p, where the value is now.
func (s *storeCore) diffAt(p unsafe.Pointer) bool {
	if s.flags&storeGone != 0 {
		return false
	}
	if !s.differsAt(p) {
		if s.kind.eq != nil {
			// Its Equal may not read what its parts are.
			s.rememberAt(p)
			s.diffKids()
		}
		return false
	}
	s.rememberAt(p)
	s.bump()
	s.diffKids()
	return true
}

func (s *storeCore) diffKids() {
	for i := 0; i < len(s.kids); i++ {
		s.kids[i].diff()
	}
}

// stale reports whether a part under the node changed with no Update:
// what development builds check as an Update starts.
func (s *storeCore) stale() bool {
	if s.flags&storeGone != 0 {
		return false
	}
	if s.kind.eq != nil && s.differs() {
		return true
	}
	if s.kind.flat || s.kind.elem != nil {
		return s.differs()
	}
	for _, k := range s.kids {
		if k.stale() {
			return true
		}
	}
	return false
}

// span returns where the value is now.
func (s *storeCore) span() (lo, hi uintptr) {
	lo = uintptr(s.ptr(s.value))
	return lo, lo + s.kind.size
}

func (s *storeCore) slotOf() int   { return s.slot }
func (s *storeCore) setSlot(i int) { s.slot = i }
func (s *storeCore) reaches() bool { return !s.kind.flat }

// touched is told that from, a kid, changed with an Update of its own,
// at lo to hi: the kids it may have changed too are diffed, and the node
// tells its readers and its parent in turn.
func (s *storeCore) touched(from storeKid, lo, hi uintptr, deep bool) {
	for i := 0; i < len(s.kids); i++ {
		k := s.kids[i]
		if k == from {
			continue
		}
		if deep || k.reaches() {
			// The write may have gone through a pointer, or k may
			// reach what it wrote through one.
			k.diff()
			continue
		}
		if klo, khi := k.span(); klo < hi && lo < khi {
			k.diff()
		}
	}
	if s.flags&storeGone != 0 {
		return
	}
	// As in Update, the parent's comparison may still differ.
	changed := s.differs()
	if !changed && s.kind.eq == nil {
		return
	}
	s.remember()
	if changed {
		s.bump()
	}
	if s.moved != nil {
		s.moved()
	}
	if s.parent != nil {
		s.parent.touched(s, lo, hi, deep)
	}
}

// keep adds k to the kids until the current owner goes.
func (s *storeCore) keep(k storeKid) {
	s.addKid(k)
	OnCleanup(func() { s.removeKid(k) })
}

func (s *storeCore) addKid(k storeKid) {
	k.setSlot(len(s.kids))
	s.kids = append(s.kids, k)
}

// removeKid takes k out of the kids, putting the last in its place.
func (s *storeCore) removeKid(k storeKid) {
	i, last := k.slotOf(), len(s.kids)-1
	if i > last || s.kids[i] != k {
		return
	}
	s.kids[i] = s.kids[last]
	s.kids[i].setSlot(i)
	s.kids[last] = nil
	s.kids = s.kids[:last]
}

// StoreView is what ui.ForStore registers on a store of a slice to keep its
// rows: an Update reaching the slice diffs it.
type StoreView interface {
	// Diff diffs the rows against the slice now, and reports whether
	// anything changed.
	Diff() bool
	// Span returns where the slice's elements are now.
	Span() (lo, hi uintptr)
	// Stale reports whether a row changed with no Update.
	Stale() bool
}

// View is a StoreView under the store of a slice, and the parent of the
// rows' nodes.
type View struct {
	v      StoreView
	parent storeParent
	slot   int
}

// AddView registers v under s, a store of a slice, until the current owner
// goes, and returns what its rows' nodes are under.
func AddView[T any](s *Store[T], v StoreView) *View {
	s.core.ready(&s.value, unsafe.Pointer(&s.snap))
	w := &View{v: v, parent: &s.core}
	s.core.keep(w)
	return w
}

func (w *View) diff() bool             { return w.v.Diff() }
func (w *View) span() (lo, hi uintptr) { return w.v.Span() }
func (w *View) stale() bool            { return w.v.Stale() }
func (w *View) slotOf() int            { return w.slot }
func (w *View) setSlot(i int)          { w.slot = i }
func (w *View) reaches() bool          { return true }

// touched is told that a row changed with its own Update: its siblings are
// parts of the same slice, which it did not write, and the store of the
// slice is told.
func (w *View) touched(from storeKid, lo, hi uintptr, deep bool) {
	w.parent.touched(w, lo, hi, deep)
}

// StoreKind is how a store tells that a value of a type changed.
type StoreKind struct {
	typ  reflect.Type
	size uintptr
	// copies are the spans copyTo copies a value by, for a flat type, or
	// copier copies it whole; equals and equaler are the same for ==.
	copies, equals spans
	copier         func(dst, src unsafe.Pointer)
	equaler        func(a, b unsafe.Pointer) bool
	// flat says == compares the whole value, and that nothing in it is
	// shared with other values: it holds no pointer, slice, map,
	// interface, channel or func.
	flat bool
	// elem, for a pointer to a flat type, is that type: the value
	// pointed to is compared, with elemEqual, against a copy.
	elem      reflect.Type
	elemEqual func(a, b unsafe.Pointer) bool
	elemCopy  func(dst, src unsafe.Pointer)
	// eq is the type's Equal method, func (T) Equal(T) bool, at two
	// addresses: what the store compares with, against a shallow copy.
	eq func(a, b unsafe.Pointer) bool
	// reflected says eq calls the method by reflection: a store made with
	// its type known takes a kind of its own.
	reflected bool
}

// copyTo copies a value from src to dst.
func (k *StoreKind) copyTo(dst, src unsafe.Pointer) {
	if k.copier != nil {
		k.copier(dst, src)
		return
	}
	k.copies.copy(dst, src)
}

// same is == for a flat type.
func (k *StoreKind) same(a, b unsafe.Pointer) bool {
	if k.equaler != nil {
		return k.equaler(a, b)
	}
	return k.equals.equal(a, b)
}

// deep says the value holds what may change without == or its Equal
// seeing it: every Update reaching it may have changed it.
func (k *StoreKind) deep() bool { return k.wide() && k.eq == nil }

// wide says a write of the value may reach memory outside it, through
// a pointer, slice or map in it, which other parts may hold.
func (k *StoreKind) wide() bool { return !k.flat && k.elem == nil }

// equaler is a type with an Equal method, as time.Time's.
type equaler[T any] interface{ Equal(T) bool }

// equalMethod returns T's Equal method at two addresses, or nil for a
// type without one. It is called on a pointer when it can be, which
// boxes nothing.
func equalMethod[T any]() func(a, b unsafe.Pointer) bool {
	if _, ok := any((*T)(nil)).(equaler[T]); ok {
		return func(a, b unsafe.Pointer) bool { return any((*T)(a)).(equaler[T]).Equal(*(*T)(b)) }
	}
	var zero T
	if _, ok := any(zero).(equaler[T]); ok {
		return func(a, b unsafe.Pointer) bool { return any(*(*T)(a)).(equaler[T]).Equal(*(*T)(b)) }
	}
	return nil
}

// timeEqual is time.Time's Equal.
func timeEqual(a, b unsafe.Pointer) bool { return (*time.Time)(a).Equal(*(*time.Time)(b)) }

// equalMethodOf is equalMethod for a type known only as t, calling the
// method by reflection: for a zero Store of a type with an Equal, whose
// methods must not name what compares T (see Store).
func equalMethodOf(t reflect.Type) func(a, b unsafe.Pointer) bool {
	if t == reflect.TypeFor[time.Time]() {
		return timeEqual
	}
	r := t
	if t.Kind() == reflect.Interface {
		return nil
	} else if t.Kind() != reflect.Pointer {
		r = reflect.PointerTo(t)
	}
	m, ok := r.MethodByName("Equal")
	if !ok || m.Type.NumIn() != 2 || m.Type.In(1) != t || m.Type.IsVariadic() || m.Type.NumOut() != 1 || m.Type.Out(0) != reflect.TypeFor[bool]() {
		return nil
	}
	return func(a, b unsafe.Pointer) bool {
		x := reflect.NewAt(t, a)
		if r == t {
			x = x.Elem()
		}
		return m.Func.Call([]reflect.Value{x, reflect.NewAt(t, b).Elem()})[0].Bool()
	}
}

// kinds are the kinds of the types stores were made for, by type: an
// app may make its stores on any goroutine, before it hands them to the
// UI's.
var (
	kindsMu sync.Mutex
	kinds   map[reflect.Type]*StoreKind
)

// KindOf returns how stores tell values of T changed.
func KindOf[T any]() *StoreKind { return kindOf(reflect.TypeFor[T](), equalMethod[T]) }

// kindOf is KindOf for type t, whose Equal method equal returns; nil for
// what knows t only by reflection.
func kindOf(t reflect.Type, equal func() func(a, b unsafe.Pointer) bool) *StoreKind {
	kindsMu.Lock()
	defer kindsMu.Unlock()
	k := kinds[t]
	if k != nil && (k.eq == nil || !k.reflected || equal == nil) {
		return k
	}
	k = &StoreKind{typ: t, size: t.Size(), flat: flatType(t)}
	var ok bool
	if k.copies, ok = spansOf(t, true); !ok {
		k.copier = copyFunc(t)
	}
	if equal != nil {
		k.eq = equal()
	} else {
		k.eq = equalMethodOf(t)
		k.reflected = true
	}
	if k.flat {
		if k.equals, ok = spansOf(t, false); !ok {
			k.equaler = equalFunc(t)
		}
	} else if t.Kind() == reflect.Pointer && flatType(t.Elem()) {
		k.elem = t.Elem()
		k.elemEqual, k.elemCopy = equalFunc(t.Elem()), copyFunc(t.Elem())
	}
	if kinds == nil {
		kinds = map[reflect.Type]*StoreKind{}
	}
	kinds[t] = k
	return k
}

// copyFunc returns what copies a value of type t from src to dst.
func copyFunc(t reflect.Type) func(dst, src unsafe.Pointer) {
	switch t.Kind() {
	case reflect.Pointer, reflect.Map, reflect.Chan, reflect.Func, reflect.UnsafePointer:
		return func(dst, src unsafe.Pointer) { *(*unsafe.Pointer)(dst) = *(*unsafe.Pointer)(src) }
	}
	if spans, ok := spansOf(t, true); ok {
		return spans.copy
	}
	return func(dst, src unsafe.Pointer) { reflect.NewAt(t, dst).Elem().Set(reflect.NewAt(t, src).Elem()) }
}

// flatType reports whether == compares values of t whole: they hold no
// pointer, slice, map, interface, channel or func.
func flatType(t reflect.Type) bool {
	switch t.Kind() {
	case reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64, reflect.Complex64, reflect.Complex128, reflect.String:
		return true
	case reflect.Array:
		return t.Len() == 0 || flatType(t.Elem())
	case reflect.Struct:
		for i := range t.NumField() {
			if !flatType(t.Field(i).Type) {
				return false
			}
		}
		return true
	}
	return false
}

// equalFunc returns == for values of t, a flat type, at two addresses.
func equalFunc(t reflect.Type) func(a, b unsafe.Pointer) bool {
	if spans, ok := spansOf(t, false); ok {
		return spans.equal
	}
	// An array too long to spell out.
	n, size, eq := t.Len(), t.Elem().Size(), equalFunc(t.Elem())
	return func(a, b unsafe.Pointer) bool {
		for i := range n {
			if !eq(unsafe.Add(a, uintptr(i)*size), unsafe.Add(b, uintptr(i)*size)) {
				return false
			}
		}
		return true
	}
}

// span is a part of a flat value that compares or copies in one go: size
// bytes at off, a string, or one that eq compares.
type span struct {
	off, size uintptr
	eq        func(a, b unsafe.Pointer) bool
}

// text is the size of a span that is a string.
const text = ^uintptr(0)

type spans []span

func (s spans) equal(a, b unsafe.Pointer) bool {
	for i := range s {
		s := &s[i]
		a, b := unsafe.Add(a, s.off), unsafe.Add(b, s.off)
		switch {
		case s.size == 8:
			if *(*uint64)(a) != *(*uint64)(b) {
				return false
			}
		case s.size == text:
			if *(*string)(a) != *(*string)(b) {
				return false
			}
		case s.eq != nil:
			if !s.eq(a, b) {
				return false
			}
		case unsafe.String((*byte)(a), s.size) != unsafe.String((*byte)(b), s.size):
			return false
		}
	}
	return true
}

func (s spans) copy(dst, src unsafe.Pointer) {
	for i := range s {
		s := &s[i]
		dst, src := unsafe.Add(dst, s.off), unsafe.Add(src, s.off)
		if s.size == text {
			*(*string)(dst) = *(*string)(src)
		} else {
			copy(unsafe.Slice((*byte)(dst), s.size), unsafe.Slice((*byte)(src), s.size))
		}
	}
}

// spansOf returns the spans that compare the values of t as == does or,
// for copying, that copy them: none for a type that is not flat, or that
// takes too many.
func spansOf(t reflect.Type, copying bool) (s spans, ok bool) {
	const most = 64
	var add func(t reflect.Type, off uintptr) bool
	add = func(t reflect.Type, off uintptr) bool {
		if len(s) > most {
			return false
		}
		n := t.Size()
		var eq func(a, b unsafe.Pointer) bool
		switch t.Kind() {
		case reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
			reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		case reflect.Float32:
			eq = equalAt[float32]
		case reflect.Float64:
			eq = equalAt[float64]
		case reflect.Complex64:
			eq = equalAt[complex64]
		case reflect.Complex128:
			eq = equalAt[complex128]
		case reflect.String:
			s = append(s, span{off: off, size: text})
			return true
		case reflect.Array:
			for i := range t.Len() {
				if !add(t.Elem(), off+uintptr(i)*t.Elem().Size()) {
					return false
				}
			}
			return true
		case reflect.Struct:
			for i := range t.NumField() {
				// == skips blank fields.
				if f := t.Field(i); (copying || f.Name != "_") && !add(f.Type, off+f.Offset) {
					return false
				}
			}
			return true
		default:
			return false
		}
		if eq != nil && !copying {
			s = append(s, span{off, 0, eq})
		} else if l := len(s) - 1; l >= 0 && s[l].size != text && s[l].eq == nil && s[l].off+s[l].size == off {
			s[l].size += n // It follows on the last.
		} else {
			s = append(s, span{off: off, size: n})
		}
		return true
	}
	ok = add(t, 0)
	return s, ok
}

func equalAt[T comparable](a, b unsafe.Pointer) bool { return *(*T)(a) == *(*T)(b) }
