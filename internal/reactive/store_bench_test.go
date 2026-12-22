package reactive

import "testing"

type benchRow struct {
	ID, Count int
	Title     string
	Done      bool
}

type benchModel struct {
	Rows  []benchRow
	Title string
	Head  benchRow
	Last  *benchRow
}

func benchStores(b *testing.B, run func(root *Store[benchModel], head *Store[benchRow])) {
	var held struct{ st Store[benchModel] }
	o := NewRoot()
	defer o.Dispose()
	o.Run(func() {
		held.st.Set(benchModel{Rows: make([]benchRow, 100), Last: &benchRow{}})
		head := held.st.Field(func(m *benchModel) *benchRow { return &m.Head })
		title := held.st.Field(func(m *benchModel) *string { return &m.Title })
		last := held.st.Field(func(m *benchModel) **benchRow { return &m.Last })
		NewEffect(func() { head.Get(); title.Get(); last.Get() })
		b.ReportAllocs()
		b.ResetTimer()
		run(&held.st, head)
	})
}

func BenchmarkStoreGet(b *testing.B) {
	benchStores(b, func(root *Store[benchModel], head *Store[benchRow]) {
		for b.Loop() {
			root.Peek()
		}
	})
}

func BenchmarkStorePartGet(b *testing.B) {
	benchStores(b, func(root *Store[benchModel], head *Store[benchRow]) {
		for b.Loop() {
			head.Peek()
		}
	})
}

func BenchmarkStorePartUpdate(b *testing.B) {
	benchStores(b, func(root *Store[benchModel], head *Store[benchRow]) {
		Untrack(func() struct{} {
			for b.Loop() {
				Handle(func() { head.Update(func(r *benchRow) { r.Count++ }) })
			}
			return struct{}{}
		})
	})
}

func BenchmarkStoreUpdateOther(b *testing.B) {
	benchStores(b, func(root *Store[benchModel], head *Store[benchRow]) {
		for b.Loop() {
			Handle(func() { root.Update(func(m *benchModel) { m.Rows[1].Count++ }) })
		}
	})
}

func BenchmarkStoreFlat(b *testing.B) {
	s := NewStore(benchRow{Title: "a"})
	b.ReportAllocs()
	for b.Loop() {
		s.Update(func(r *benchRow) { r.Count++ })
	}
}

func BenchmarkZeroSignalSet(b *testing.B) {
	var s Signal[int]
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		i++
		s.Set(i / 2)
	}
}
