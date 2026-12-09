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

func heapLessInt(i, j *structure.Item) bool {
	return i.Value.(int) < j.Value.(int)
}

func TestHeapPushPopOrderAndIndices(t *testing.T) {
	h := structure.NewHeap()
	h.SetLessFn(heapLessInt)

	checkIndices := func() {
		t.Helper()
		for i := 0; i < h.Len(); i++ {
			if got := h.Take(i).Index(); got != i {
				t.Fatalf("item at position %d has index %d", i, got)
			}
		}
	}

	low := &structure.Item{Value: 1}
	mid := &structure.Item{Value: 2}
	high := &structure.Item{Value: 3}
	for _, item := range []*structure.Item{high, low, mid} {
		h.Push(item)
		checkIndices()
	}
	if got := h.Take(); got != low {
		t.Fatalf("heap root = %v, want %v", got, low)
	}

	for _, want := range []*structure.Item{low, mid, high} {
		got := h.Pop()
		if got != want {
			t.Fatalf("Pop() = %v, want %v", got, want)
		}
		if got.Index() != -1 {
			t.Fatalf("popped item index = %d, want -1", got.Index())
		}
		checkIndices()
	}
	if got := h.Len(); got != 0 {
		t.Fatalf("Len() = %d, want 0", got)
	}
}

func TestHeapSetWithoutPositionCallback(t *testing.T) {
	h := structure.NewHeap()
	h.SetLessFn(heapLessInt)
	h.Push(&structure.Item{Value: 1})
	stored := &structure.Item{Value: 2}
	h.Push(stored)

	h.Set(1, &structure.Item{Value: 3})

	if got := h.Take(1); got != stored || got.Index() != 1 {
		t.Fatalf("item at position 1 = %v, want original item with index 1", got)
	}
	if got := stored.Value; got != 2 {
		t.Fatalf("stored value = %v, want 2", got)
	}
}

func TestHeapSetWithNilPositionCallback(t *testing.T) {
	h := structure.NewHeap()
	stored := &structure.Item{Value: 1}
	replacement := &structure.Item{Value: 2}
	h.Push(stored)
	h.SetPosFn(nil)

	h.Set(-1, replacement)
	h.Set(h.Len(), replacement)
	if got := stored.Value; got != 1 {
		t.Fatalf("stored value after invalid indices = %v, want 1", got)
	}

	defer func() {
		if recover() == nil {
			t.Error("Set with an explicitly nil position callback did not panic")
		}
		if got := stored.Value; got != replacement.Value {
			t.Errorf("stored value after Set = %v, want %v", got, replacement.Value)
		}
	}()
	h.Set(0, replacement)
}

func TestHeapSetPositionCallback(t *testing.T) {
	h := structure.NewHeap()
	h.SetLessFn(heapLessInt)
	stored := &structure.Item{Value: 2}
	replacement := &structure.Item{Value: 3}
	calls := 0
	h.SetPosFn(func(item *structure.Item, index int) {
		calls++
		if item != replacement || index != 1 {
			t.Fatalf("position callback got (%p, %d), want (%p, 1)", item, index, replacement)
		}
		if stored.Value != replacement.Value {
			t.Fatalf("stored value during callback = %v, want %v", stored.Value, replacement.Value)
		}
	})

	h.Push(&structure.Item{Value: 1})
	h.Push(stored)
	h.Set(-1, replacement)
	h.Set(h.Len(), replacement)
	h.Set(1, replacement)
	if calls != 1 {
		t.Fatalf("position callback called %d times, want 1", calls)
	}
	if got := h.Take(1); got != stored || got.Index() != 1 {
		t.Fatalf("item at position 1 = %v, want original item with index 1", got)
	}
}

var heapConfigureSink *structure.Heap

func BenchmarkHeapConfigure(b *testing.B) {
	h := structure.NewHeap()
	setPos := func(*structure.Item, int) {}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		h.SetLessFn(heapLessInt)
		h.SetPosFn(setPos)
	}
	heapConfigureSink = h
}
