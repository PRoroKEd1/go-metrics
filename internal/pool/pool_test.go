package pool

import "testing"

type testItem struct {
	Value int
	Text  string
}

func (ti *testItem) Reset() {
	if ti == nil {
		return
	}
	ti.Value = 0
	ti.Text = ""
}

func TestPool_GetAndPut(t *testing.T) {
	p := New(func() *testItem {
		return &testItem{}
	})

	item := p.Get()
	if item == nil {
		t.Fatalf("ожидался объект из пула, получен nil")
	}
	item.Value = 42
	item.Text = "dirty"
	p.Put(item)

	reused := p.Get()
	if reused.Value != 0 || reused.Text != "" {
		t.Errorf("ожидался сброшенный объект (0, ''), получено (%d, %q)", reused.Value, reused.Text)
	}
}

func TestPool_DefaultNewWithoutFunc(t *testing.T) {
	p := New[*testItem]()
	item := p.Get()
	if item == nil {
		t.Fatalf("ожидался автоматически созданный объект, получен nil")
	}
	item.Value = 99
	p.Put(item)

	reused := p.Get()
	if reused.Value != 0 {
		t.Errorf("ожидался 0 после Reset, получено %d", reused.Value)
	}
}
