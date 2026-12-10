// Copyright 2020 gostalkd
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package structure_test

import (
	"testing"

	"github.com/gostalk/gostalkd/structure"
)

type TestHeapValue struct {
	A   string
	pri int
}

func TestHeap_Push(t *testing.T) {
	h := structure.NewHeap()
	h.SetLessFn(func(i, j *structure.Item) bool {
		return i.Value.(*TestHeapValue).pri < j.Value.(*TestHeapValue).pri
	})

	h.Push(&structure.Item{
		Value: &TestHeapValue{
			A:   "v1",
			pri: 1,
		},
	})

	h.Push(&structure.Item{
		Value: &TestHeapValue{
			A:   "v2",
			pri: 2,
		},
	})
}

func TestHeap_PushBubblesAcrossTwoLevels(t *testing.T) {
	h := structure.NewHeap()
	h.SetLessFn(func(i, j *structure.Item) bool {
		return i.Value.(*TestHeapValue).pri < j.Value.(*TestHeapValue).pri
	})

	priorities := [...]int{10, 20, 30, 40, 50, 60, 5}
	var items [len(priorities)]*structure.Item
	for i, pri := range priorities {
		items[i] = &structure.Item{Value: &TestHeapValue{pri: pri}}
		h.Push(items[i])
	}

	if got := h.Len(); got != len(items) {
		t.Fatalf("Len() after push = %d, want %d", got, len(items))
	}
	if got := h.Take(); got != items[6] {
		t.Fatalf("Take() = %p, want inserted minimum %p", got, items[6])
	}

	// Priority 5 bubbles from slot 6 through slot 2 to the root.
	// Priorities 10 and 30 move to slots 2 and 6, and all other items stay put.
	for slot, insertedAt := range [...]int{6, 1, 0, 3, 4, 5, 2} {
		item := items[insertedAt]
		if got := h.Take(slot); got != item {
			t.Errorf("Take(%d) = %p, want %p (priority %d)", slot, got, item, priorities[insertedAt])
		}
		index := item.Index()
		if index != slot {
			t.Errorf("priority %d has index %d, want %d", priorities[insertedAt], index, slot)
		}
		if got := h.Take(index); got != item {
			t.Errorf("Take(Index()) for priority %d = %p, want %p", priorities[insertedAt], got, item)
		}
	}
}

func TestHeap_Pop(t *testing.T) {
	h := structure.NewHeap()
	h.SetLessFn(func(i, j *structure.Item) bool {
		return i.Value.(*TestHeapValue).pri < j.Value.(*TestHeapValue).pri
	})

	h.Push(&structure.Item{
		Value: &TestHeapValue{
			A:   "v1",
			pri: 1,
		},
	})

	h.Push(&structure.Item{
		Value: &TestHeapValue{
			A:   "v2",
			pri: 2,
		},
	})

	v1 := h.Pop()
	v2 := h.Pop()
	t.Logf("value: %#v, index=%d", v1.Value, v1.Index())
	t.Logf("value: %#v, index=%d", v2.Value, v2.Index())
}

func TestHeap_PopDuplicatePriorities(t *testing.T) {
	h := structure.NewHeap()
	h.SetLessFn(func(i, j *structure.Item) bool {
		return i.Value.(*TestHeapValue).pri > j.Value.(*TestHeapValue).pri
	})

	remaining := make(map[*structure.Item]struct{})
	for _, pri := range []int{3, 1, 3, 2, 1} {
		item := &structure.Item{Value: &TestHeapValue{pri: pri}}
		remaining[item] = struct{}{}
		h.Push(item)
	}

	for i, want := range []int{3, 3, 2, 1, 1} {
		if h.Len() == 0 {
			t.Fatalf("heap is empty before pop %d", i+1)
		}
		item := h.Pop()
		if _, ok := remaining[item]; !ok {
			t.Fatalf("pop %d returned unexpected or repeated item %p", i+1, item)
		}
		delete(remaining, item)
		if got := item.Value.(*TestHeapValue).pri; got != want {
			t.Errorf("pop %d priority = %d, want %d", i+1, got, want)
		}
		if got := item.Index(); got != -1 {
			t.Errorf("pop %d item index = %d, want -1", i+1, got)
		}
	}
	if got := h.Len(); got != 0 {
		t.Errorf("heap length after draining = %d, want 0", got)
	}
}

func TestHeap_Take(t *testing.T) {
	h := structure.NewHeap()
	h.SetLessFn(func(i, j *structure.Item) bool {
		return i.Value.(*TestHeapValue).pri < j.Value.(*TestHeapValue).pri
	})

	h.Push(&structure.Item{
		Value: &TestHeapValue{
			A:   "v1",
			pri: 1,
		},
	})

	h.Push(&structure.Item{
		Value: &TestHeapValue{
			A:   "v2",
			pri: 2,
		},
	})

	t.Logf("value: %#v, index=%d", h.Take().Value, h.Take().Index())

	v1 := h.Pop()
	t.Logf("value: %#v, index=%d", v1.Value, v1.Index())
	t.Logf("value: %#v, index=%d", h.Take().Value, h.Take().Index())
}

func TestHeap_TakeLookupContract(t *testing.T) {
	h := structure.NewHeap()
	if got := h.Take(); got != nil {
		t.Fatalf("Take() on empty heap = %p, want nil", got)
	}
	h.SetLessFn(func(i, j *structure.Item) bool {
		return i.Value.(*TestHeapValue).pri < j.Value.(*TestHeapValue).pri
	})

	items := []*structure.Item{
		{Value: &TestHeapValue{pri: 1}},
		{Value: &TestHeapValue{pri: 2}},
	}
	for _, item := range items {
		h.Push(item)
	}
	n := h.Len()
	if n != len(items) {
		t.Fatalf("Len() after push = %d, want %d", n, len(items))
	}

	assertUnchanged := func(t *testing.T) {
		t.Helper()
		if got := h.Len(); got != n {
			t.Fatalf("Len() = %d, want %d", got, n)
		}
		if got := h.Take(); got != items[0] {
			t.Fatalf("Take() = %p, want root %p", got, items[0])
		}
		for slot, item := range items {
			if got := item.Index(); got != slot {
				t.Errorf("item %p has index %d, want %d", item, got, slot)
			}
		}
	}

	assertUnchanged(t)
	if got := h.Take(1); got != items[1] {
		t.Fatalf("Take(1) = %p, want %p", got, items[1])
	}
	assertUnchanged(t)

	for _, index := range []int{-1, n, n + 1} {
		if got := h.Take(index); got != nil {
			t.Fatalf("Take(%d) = %p, want nil", index, got)
		}
		assertUnchanged(t)
	}

	t.Run("only_first_index", func(t *testing.T) {
		if got := h.Take(1, n); got != items[1] {
			t.Fatalf("Take(1, %d) = %p, want %p", n, got, items[1])
		}
		assertUnchanged(t)
		if got := h.Take(n, 1); got != nil {
			t.Fatalf("Take(%d, 1) = %p, want nil", n, got)
		}
		assertUnchanged(t)
	})
}

func TestHeap_Set(t *testing.T) {
	h := structure.NewHeap()
	h.SetLessFn(func(i, j *structure.Item) bool {
		return i.Value.(*TestHeapValue).pri < j.Value.(*TestHeapValue).pri
	})
	h.SetPosFn(func(item *structure.Item, i int) {
		t.Logf("value: %#v, index=%d", item, i)
	})

	v1 := &structure.Item{
		Value: &TestHeapValue{
			A:   "v1",
			pri: 1,
		},
	}
	v2 := &structure.Item{
		Value: &TestHeapValue{
			A:   "v2",
			pri: 2,
		},
	}

	h.Push(v1)
	h.Push(v2)

	v1.Value.(*TestHeapValue).A = "v3"

	h.Set(0, v1)

	t.Logf("value: %#v, index=%d", h.Take().Value, h.Take().Index())
}

func TestHeap_Remove(t *testing.T) {
	h := structure.NewHeap()
	h.SetLessFn(func(i, j *structure.Item) bool {
		return i.Value.(*TestHeapValue).pri < j.Value.(*TestHeapValue).pri
	})

	v1 := &structure.Item{
		Value: &TestHeapValue{
			A:   "v1",
			pri: 1,
		},
	}
	v2 := &structure.Item{
		Value: &TestHeapValue{
			A:   "v2",
			pri: 2,
		},
	}
	h.Push(v1)
	h.Push(v2)

	t.Logf("value: %#v", h.Take(0).Value)
	t.Logf("value: %#v", h.Take(1).Value)

	h.Remove(1)

	t.Logf("value: %#v", h.Take(1))
}

func TestHeap_RemoveNonRootAndDrain(t *testing.T) {
	h := structure.NewHeap()
	h.SetLessFn(func(i, j *structure.Item) bool {
		return i.Value.(*TestHeapValue).pri < j.Value.(*TestHeapValue).pri
	})

	items := make([]*structure.Item, 5)
	for i := range items {
		items[i] = &structure.Item{Value: &TestHeapValue{pri: i + 1}}
		h.Push(items[i])
	}

	// Removing slot 1 replaces priority 2 with priority 5, which must sink below priority 4.
	removed, moved := items[1], items[3]
	before := moved.Index()
	if got := h.Remove(1); got != removed {
		t.Fatalf("Remove(1) = %p, want %p", got, removed)
	}
	if got := removed.Index(); got != -1 {
		t.Fatalf("removed item index = %d, want -1", got)
	}
	if moved.Index() == before {
		t.Fatalf("priority 4 stayed at index %d after removal", before)
	}
	if got, want := h.Len(), len(items)-1; got != want {
		t.Fatalf("heap length after removal = %d, want %d", got, want)
	}
	for slot := 0; slot < h.Len(); slot++ {
		item := h.Take(slot)
		if item == nil {
			t.Fatalf("Take(%d) returned nil", slot)
		}
		if index := item.Index(); index != slot {
			t.Errorf("item in slot %d has index %d", slot, index)
		}
		if got := h.Take(item.Index()); got != item {
			t.Errorf("Take(Index()) for slot %d = %p, want %p", slot, got, item)
		}
	}

	for _, want := range items {
		if want == removed {
			continue
		}
		got := h.Pop()
		if got != want {
			t.Fatalf("Pop() = %p, want %p (priority %d)", got, want, want.Value.(*TestHeapValue).pri)
		}
		if index := got.Index(); index != -1 {
			t.Errorf("popped item index = %d, want -1", index)
		}
	}
	if got := h.Len(); got != 0 {
		t.Errorf("heap length after draining = %d, want 0", got)
	}
}
