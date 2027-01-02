package deque

import (
	"fmt"
	"iter"
	"math"
	"math/bits"
	"slices"
	"testing"
	"unicode"
)

func TestEmpty(t *testing.T) {
	q := new(Deque[string])
	if q.Len() != 0 {
		t.Error("q.Len() =", q.Len(), "expect 0")
	}
	if q.Cap() != 0 {
		t.Error("expected q.Cap() == 0")
	}
	idx := q.Index(func(item string) bool {
		return true
	})
	if idx != -1 {
		t.Error("should return -1 index for nil deque")
	}
	idx = q.RIndex(func(item string) bool {
		return true
	})
	if idx != -1 {
		t.Error("should return -1 index for nil deque")
	}
}

func TestNil(t *testing.T) {
	var q *Deque[int]
	if q.Len() != 0 {
		t.Error("expected q.Len() == 0")
	}
	if q.Cap() != 0 {
		t.Error("expected q.Cap() == 0")
	}
	q.Rotate(5)
	idx := q.Index(func(item int) bool {
		return true
	})
	if idx != -1 {
		t.Error("should return -1 index for nil deque")
	}
	idx = q.RIndex(func(item int) bool {
		return true
	})
	if idx != -1 {
		t.Error("should return -1 index for nil deque")
	}
}

func TestFrontBack(t *testing.T) {
	var q Deque[string]
	q.PushBack("foo")
	q.PushBack("bar")
	q.PushBack("baz")
	if q.Front() != "foo" {
		t.Error("wrong value at front of queue")
	}
	if q.Back() != "baz" {
		t.Error("wrong value at back of queue")
	}

	if q.PopFront() != "foo" {
		t.Error("wrong value removed from front of queue")
	}
	if q.Front() != "bar" {
		t.Error("wrong value remaining at front of queue")
	}
	if q.Back() != "baz" {
		t.Error("wrong value remaining at back of queue")
	}

	if q.PopBack() != "baz" {
		t.Error("wrong value removed from back of queue")
	}
	if q.Front() != "bar" {
		t.Error("wrong value remaining at front of queue")
	}
	if q.Back() != "bar" {
		t.Error("wrong value remaining at back of queue")
	}
}

func TestGrowShrinkBack(t *testing.T) {
	var q Deque[int]
	const size = minCapacity * 2

	for i := range size {
		if q.Len() != i {
			t.Error("q.Len() =", q.Len(), "expected", i)
		}
		q.PushBack(i)
	}
	bufLen := len(q.buf)

	// Remove from back.
	for i := size; i > 0; i-- {
		if q.Len() != i {
			t.Error("q.Len() =", q.Len(), "expected", i)
		}
		x := q.PopBack()
		if x != i-1 {
			t.Error("q.PopBack() =", x, "expected", i-1)
		}
	}
	if q.Len() != 0 {
		t.Error("q.Len() =", q.Len(), "expected 0")
	}
	if len(q.buf) == bufLen {
		t.Error("queue buffer did not shrink")
	}
}

func TestGrowShrinkFront(t *testing.T) {
	var q Deque[int]
	const size = minCapacity * 2

	for i := range size {
		if q.Len() != i {
			t.Error("q.Len() =", q.Len(), "expected", i)
		}
		q.PushBack(i)
	}
	bufLen := len(q.buf)

	// Remove from Front
	for i := range size {
		if q.Len() != size-i {
			t.Error("q.Len() =", q.Len(), "expected", minCapacity*2-i)
		}
		x := q.PopFront()
		if x != i {
			t.Error("q.PopBack() =", x, "expected", i)
		}
	}
	if q.Len() != 0 {
		t.Error("q.Len() =", q.Len(), "expected 0")
	}
	if len(q.buf) == bufLen {
		t.Error("queue buffer did not shrink")
	}
}

func TestCapacityOutOfRangePanics(t *testing.T) {
	t.Run("SetBaseCap", func(t *testing.T) {
		var q Deque[int]
		assertPanics(t, "SetBaseCap past the largest power of two should panic", func() {
			q.SetBaseCap(math.MaxInt)
		})
	})

	t.Run("Grow", func(t *testing.T) {
		var q Deque[int]
		assertPanics(t, "Grow past the largest power of two should panic", func() {
			q.Grow(math.MaxInt)
		})
	})

	t.Run("Grow past limit", func(t *testing.T) {
		var q Deque[int]
		for range 17 {
			q.PushBack(1)
		}
		assertPanics(t, "Grow that overflows the length should panic", func() {
			q.Grow(math.MaxInt - 4)
		})
	})

	t.Run("SetBaseCap to maximum", func(t *testing.T) {
		var q Deque[int]
		maxPow := 1 << (bits.UintSize - 2)
		q.SetBaseCap(maxPow)
		if q.minCap != maxPow {
			t.Fatalf("minCap = %d, want %d", q.minCap, maxPow)
		}
	})
}

func TestPushAtMaxCapacity(t *testing.T) {
	// Zero-sized elements let us fill the largest buffer without a large allocation.
	const maxCap = 1 << (bits.UintSize - 2)
	type item struct{}
	for _, tc := range []struct {
		name      string
		push      func(*Deque[item], item)
		wantIndex int
	}{
		{"PushFront", (*Deque[item]).PushFront, maxCap - 1},
		{"PushBack", (*Deque[item]).PushBack, 0},
		{"InsertNearFront", func(q *Deque[item], v item) { q.Insert(1, v) }, maxCap - 1},
		{"InsertNearBack", func(q *Deque[item], v item) { q.Insert(q.Len()-1, v) }, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var q Deque[item]
			checkState := func(wantLen, wantHead, wantTail int) {
				t.Helper()
				if q.Len() != wantLen || q.Cap() != maxCap || q.head != wantHead || q.tail != wantTail {
					t.Fatalf("got len=%d cap=%d head=%d tail=%d, want len=%d cap=%d head=%d tail=%d",
						q.Len(), q.Cap(), q.head, q.tail, wantLen, maxCap, wantHead, wantTail)
				}
			}

			q.CopyInSlice(make([]item, maxCap))
			// Start at the last slot so resetting the indices on panic is observable.
			q.PopBack()
			q.PushFront(item{})
			checkState(maxCap, maxCap-1, maxCap-1)

			assertPanics(t, "pushing past maximum capacity", func() {
				tc.push(&q, item{})
			})
			checkState(maxCap, maxCap-1, maxCap-1)

			q.PopFront()
			checkState(maxCap-1, 0, maxCap-1)
			tc.push(&q, item{})
			checkState(maxCap, tc.wantIndex, tc.wantIndex)
		})
	}
}

func TestIterPopAtMaxCapacity(t *testing.T) {
	const maxCap = 1 << (bits.UintSize - 2)
	type item struct{}
	for _, tc := range []struct {
		name string
		pop  func(*Deque[item]) iter.Seq[item]
	}{
		{"IterPopFront", (*Deque[item]).IterPopFront},
		{"IterPopBack", (*Deque[item]).IterPopBack},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var q Deque[item]
			q.CopyInSlice(make([]item, maxCap/2))
			q.PushFront(item{})
			if q.Cap() != maxCap {
				t.Fatalf("after growth: Cap() = %d, want %d", q.Cap(), maxCap)
			}

			// Stop when half full. Multiplying this length by four overflows int.
			for range tc.pop(&q) {
				break
			}
			if q.Len() != maxCap/2 || q.Cap() != maxCap {
				t.Fatalf("after one pop: Len() = %d, Cap() = %d, want %d and %d", q.Len(), q.Cap(), maxCap/2, maxCap)
			}
		})
	}
}

func TestSimple(t *testing.T) {
	var q Deque[int]

	for i := range minCapacity {
		q.PushBack(i)
	}
	if q.Front() != 0 {
		t.Fatalf("expected 0 at front, got %d", q.Front())
	}
	if q.Back() != minCapacity-1 {
		t.Fatalf("expected %d at back, got %d", minCapacity-1, q.Back())
	}

	for i := range minCapacity {
		if q.Front() != i {
			t.Error("peek", i, "had value", q.Front())
		}
		x := q.PopFront()
		if x != i {
			t.Error("remove", i, "had value", x)
		}
	}

	q.Clear()
	for i := range minCapacity {
		q.PushFront(i)
	}
	for i := minCapacity - 1; i >= 0; i-- {
		x := q.PopFront()
		if x != i {
			t.Error("remove", i, "had value", x)
		}
	}
}

func TestBufferWrap(t *testing.T) {
	var q Deque[int]

	for i := range minCapacity {
		q.PushBack(i)
	}

	for i := range 3 {
		q.PopFront()
		q.PushBack(minCapacity + i)
	}

	for i := range minCapacity {
		if q.Front() != i+3 {
			t.Error("peek", i, "had value", q.Front())
		}
		q.PopFront()
	}
}

func TestBufferWrapReverse(t *testing.T) {
	var q Deque[int]

	for i := range minCapacity {
		q.PushFront(i)
	}
	for i := range 3 {
		q.PopBack()
		q.PushFront(minCapacity + i)
	}

	for i := range minCapacity {
		if q.Back() != i+3 {
			t.Error("peek", i, "had value", q.Front())
		}
		q.PopBack()
	}
}

func TestLen(t *testing.T) {
	var q Deque[int]

	if q.Len() != 0 {
		t.Error("empty queue length not 0")
	}

	for i := range 1000 {
		q.PushBack(i)
		if q.Len() != i+1 {
			t.Error("adding: queue with", i, "elements has length", q.Len())
		}
	}
	for i := range 1000 {
		q.PopFront()
		if q.Len() != 1000-i-1 {
			t.Error("removing: queue with", 1000-i-i, "elements has length", q.Len())
		}
	}
}

func TestBack(t *testing.T) {
	var q Deque[int]

	for i := range minCapacity + 5 {
		q.PushBack(i)
		if q.Back() != i {
			t.Errorf("Back returned wrong value")
		}
	}
}

func TestGrow(t *testing.T) {
	var q Deque[int]
	assertPanics(t, "should panic when calling Grow with invalid size", func() {
		q.Grow(-1)
	})

	q.Grow(35)
	if q.Cap() != 64 {
		t.Fatal(t, "did not grow to expected capacity")
	}

	q.Grow(55)
	if q.Cap() != 64 {
		t.Fatal(t, "expected no capacity change")
	}

	q.Grow(77)
	if q.Cap() != 128 {
		t.Fatal(t, "did not grow to expected capacity")
	}

	for i := range 127 {
		q.PushBack(i)
	}
	if q.Cap() != 128 {
		t.Fatal(t, "expected no capacity change")
	}

	q.Grow(2)
	if q.Cap() != 256 {
		t.Fatal(t, "did not grow to expected capacity")
	}
}

func TestBaseCapFirstAllocation(t *testing.T) {
	t.Run("Grow", func(t *testing.T) {
		q := new(Deque[int])
		q.Grow(1)
		for i := range 5 {
			q.PushBack(i)
		}
		q.PopFront()
		if q.Cap() < minCapacity {
			t.Fatalf("Cap() should not go below %d, got %d", minCapacity, q.Cap())
		}
	})

	t.Run("Grow with base capacity", func(t *testing.T) {
		const baseCap = 1024
		q := new(Deque[int])
		q.SetBaseCap(baseCap)
		q.Grow(1)
		if q.Cap() != baseCap {
			t.Fatalf("Cap() should return %d, got %d", baseCap, q.Cap())
		}
	})

	t.Run("CopyInSlice", func(t *testing.T) {
		const baseCap = 1024
		q := new(Deque[int])
		q.SetBaseCap(baseCap)
		q.CopyInSlice([]int{1, 2, 3})
		// CopyInSlice documents itself as a shortcut for Clear plus PushBack.
		if q.Cap() != baseCap {
			t.Fatalf("Cap() should return %d, got %d", baseCap, q.Cap())
		}
	})

	t.Run("Copy", func(t *testing.T) {
		const baseCap = 1024
		src := new(Deque[int])
		for i := range 3 {
			src.PushBack(i)
		}
		q := new(Deque[int])
		q.SetBaseCap(baseCap)
		q.Copy(*src)
		if q.Cap() != baseCap {
			t.Fatalf("Cap() should return %d, got %d", baseCap, q.Cap())
		}
	})
}

func TestNew(t *testing.T) {
	const minCap = 64
	q := &Deque[string]{}
	q.SetBaseCap(minCap)
	if q.Cap() != 0 {
		t.Fatal("should not have allocated memory yet")
	}
	q.PushBack("foo")
	q.PopFront()
	if q.Len() != 0 {
		t.Fatal("Len() should return 0")
	}
	if q.Cap() != minCap {
		t.Fatalf("wrong capacity expected %d, got %d", minCap, q.Cap())
	}
	curCap := 128
	q = new(Deque[string])
	q.SetBaseCap(minCap)
	q.Grow(curCap)
	if q.Cap() != curCap {
		t.Fatalf("Cap() should return %d, got %d", curCap, q.Cap())
	}
	if q.Len() != 0 {
		t.Fatalf("Len() should return 0")
	}
	q.PushBack("foo")
	if q.Cap() != curCap {
		t.Fatalf("Cap() should return %d, got %d", curCap, q.Cap())
	}
}

func checkRotate(t *testing.T, size int) {
	var q Deque[int]
	for i := range size {
		q.PushBack(i)
	}

	for i := range q.Len() {
		x := i
		for n := range q.Len() {
			if q.At(n) != x {
				t.Fatalf("a[%d] != %d after rotate and copy", n, x)
			}
			x++
			if x == q.Len() {
				x = 0
			}
		}
		q.Rotate(1)
		if q.Back() != i {
			t.Fatal("wrong value during rotation")
		}
	}
	for i := q.Len() - 1; i >= 0; i-- {
		q.Rotate(-1)
		if q.Front() != i {
			t.Fatal("wrong value during reverse rotation")
		}
	}
}

func TestRotate(t *testing.T) {
	checkRotate(t, 10)
	checkRotate(t, minCapacity)
	checkRotate(t, minCapacity+minCapacity/2)

	var q Deque[int]
	for i := range 10 {
		q.PushBack(i)
	}
	q.Rotate(11)
	if q.Front() != 1 {
		t.Error("rotating 11 places should have been same as one")
	}
	q.Rotate(-21)
	if q.Front() != 0 {
		t.Error("rotating -21 places should have been same as one -1")
	}
	q.Rotate(q.Len())
	if q.Front() != 0 {
		t.Error("should not have rotated")
	}
	q.Clear()
	q.PushBack(0)
	q.Rotate(13)
	if q.Front() != 0 {
		t.Error("should not have rotated")
	}
}

// TestRotateAllPositions rotates partially filled deques by every amount,
// from every head position, and checks the items, the capacity, and that
// every slot outside the items is cleared.
func TestRotateAllPositions(t *testing.T) {
	for _, capacity := range []int{minCapacity, 2 * minCapacity} {
		for size := 2; size < capacity; size++ {
			for head := range capacity {
				for n := -size - 1; n <= size+1; n++ {
					var q Deque[int]
					q.SetBaseCap(capacity)
					// Move the head to the wanted buffer position.
					for range head {
						q.PushBack(0)
						q.PopFront()
					}
					for i := range size {
						q.PushBack(i + 1)
					}
					want := q.AppendToSlice(nil)
					k := (n%size + size) % size
					want = append(want[k:], want[:k]...)

					q.Rotate(n)

					if q.Cap() != capacity {
						t.Fatalf("cap %d, size %d, head %d, rotate %d: capacity changed to %d",
							capacity, size, head, n, q.Cap())
					}
					if got := q.AppendToSlice(nil); !slices.Equal(got, want) {
						t.Fatalf("cap %d, size %d, head %d, rotate %d: got %v, want %v",
							capacity, size, head, n, got, want)
					}
					// Items are never zero, so a zero marks an empty slot.
					var nonzero int
					for _, v := range q.buf {
						if v != 0 {
							nonzero++
						}
					}
					if nonzero != size {
						t.Fatalf("cap %d, size %d, head %d, rotate %d: %d slots not cleared",
							capacity, size, head, n, nonzero-size)
					}
				}
			}
		}
	}
}

func TestRotateNearFullTurn(t *testing.T) {
	for _, size := range []int{minCapacity - 1, minCapacity, minCapacity + 1} {
		for _, steps := range []int{size - 1, 1 - size, 2*size - 1, 1 - 2*size} {
			var q Deque[int]
			for i := range size {
				q.PushBack(i)
			}
			// Exercise a wrapped buffer as well as an exactly full one.
			q.Rotate(2)
			before := q.AppendToSlice(nil)
			capacity := q.Cap()
			q.Rotate(steps)
			for i, want := range before {
				j := (i - steps%size + size) % size
				if got := q.At(j); got != want {
					t.Fatalf("size %d, rotate %d: index %d = %d, want %d", size, steps, j, got, want)
				}
			}
			if q.Cap() != capacity {
				t.Fatalf("size %d, rotate %d: capacity changed from %d to %d", size, steps, capacity, q.Cap())
			}
		}
	}
}

func TestAt(t *testing.T) {
	var q Deque[int]

	for i := range 1000 {
		q.PushBack(i)
	}

	// Front to back.
	for j := 0; j < q.Len(); j++ {
		if q.At(j) != j {
			t.Errorf("wrong item at index %d", j)
		}
	}

	// Back to front
	for j := q.Len() - 1; j >= 0; j-- {
		if q.At(j) != j {
			t.Errorf("wrong item at index %d", j)
		}
	}
}

func TestSet(t *testing.T) {
	var q Deque[int]

	for i := range 1000 {
		q.PushBack(i)
		q.Set(i, i+50)
	}

	// Front to back.
	for j := 0; j < q.Len(); j++ {
		if q.At(j) != j+50 {
			t.Errorf("index %d doesn't contain %d", j, j+50)
		}
	}
}

func TestClear(t *testing.T) {
	var nilDeque *Deque[int]
	nilDeque.Clear()

	var q Deque[int]

	q.PushBack(1)
	q.PopFront()
	before := q.head
	q.Clear()
	if q.head != before {
		t.Error("clearing empty deque should have done nothing")
	}

	for i := range 100 {
		q.PushBack(i)
	}
	if q.Len() != 100 {
		t.Error("push: queue with 100 elements has length", q.Len())
	}
	cap := len(q.buf)
	q.Clear()
	if q.Len() != 0 {
		t.Error("empty queue length not 0 after clear")
	}
	if len(q.buf) != cap {
		t.Error("queue capacity changed after clear")
	}

	// Check that there are no remaining references after Clear()
	for i := 0; i < len(q.buf); i++ {
		if q.buf[i] != 0 {
			t.Error("queue has non-nil deleted elements after Clear()")
			break
		}
	}

	for i := range 128 {
		q.PushBack(i)
	}
	q.Clear()
	// Check that there are no remaining references after Clear()
	for i := 0; i < len(q.buf); i++ {
		if q.buf[i] != 0 {
			t.Error("queue has non-nil deleted elements after Clear()")
			break
		}
	}
}

func TestIndex(t *testing.T) {
	var q Deque[rune]
	for _, x := range "Hello, 世界" {
		q.PushBack(x)
	}
	idx := q.Index(func(item rune) bool {
		c := item
		return unicode.Is(unicode.Han, c)
	})
	if idx != 7 {
		t.Fatal("Expected index 7, got", idx)
	}
	idx = q.Index(func(item rune) bool {
		c := item
		return c == 'H'
	})
	if idx != 0 {
		t.Fatal("Expected index 0, got", idx)
	}
	idx = q.Index(func(item rune) bool {
		return false
	})
	if idx != -1 {
		t.Fatal("Expected index -1, got", idx)
	}
}

func TestRIndex(t *testing.T) {
	var q Deque[rune]
	for _, x := range "Hello, 世界" {
		q.PushBack(x)
	}
	idx := q.RIndex(func(item rune) bool {
		c := item
		return unicode.Is(unicode.Han, c)
	})
	if idx != 8 {
		t.Fatal("Expected index 8, got", idx)
	}
	idx = q.RIndex(func(item rune) bool {
		c := item
		return c == 'H'
	})
	if idx != 0 {
		t.Fatal("Expected index 0, got", idx)
	}
	idx = q.RIndex(func(item rune) bool {
		return false
	})
	if idx != -1 {
		t.Fatal("Expected index -1, got", idx)
	}
}

func TestInsert(t *testing.T) {
	q := new(Deque[rune])
	for _, x := range "ABCDEFG" {
		q.PushBack(x)
	}
	q.Insert(4, 'x') // ABCDxEFG
	if q.At(4) != 'x' {
		t.Error("expected x at position 4, got", q.At(4))
	}

	q.Insert(2, 'y') // AByCDxEFG
	if q.At(2) != 'y' {
		t.Error("expected y at position 2")
	}
	if q.At(5) != 'x' {
		t.Error("expected x at position 5")
	}

	q.Insert(0, 'b') // bAByCDxEFG
	if q.Front() != 'b' {
		t.Error("expected b inserted at front, got", q.Front())
	}

	q.Insert(q.Len(), 'e') // bAByCDxEFGe

	for i, x := range "bAByCDxEFGe" {
		if q.PopFront() != x {
			t.Error("expected", x, "at position", i)
		}
	}

	qs := new(Deque[string])
	qs.Grow(16)

	for i := 0; i < qs.Cap(); i++ {
		qs.PushBack(fmt.Sprint(i))
	}
	// deque: 0 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15
	// buffer: [0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15]
	for i := 0; i < qs.Cap()/2; i++ {
		qs.PopFront()
	}
	// deque: 8 9 10 11 12 13 14 15
	// buffer: [_,_,_,_,_,_,_,_,8,9,10,11,12,13,14,15]
	for i := 0; i < qs.Cap()/4; i++ {
		qs.PushBack(fmt.Sprint(qs.Cap() + i))
	}
	// deque: 8 9 10 11 12 13 14 15 16 17 18 19
	// buffer: [16,17,18,19,_,_,_,_,8,9,10,11,12,13,14,15]

	at := qs.Len() - 2
	qs.Insert(at, "x")
	// deque: 8 9 10 11 12 13 14 15 16 17 x 18 19
	// buffer: [16,17,x,18,19,_,_,_,8,9,10,11,12,13,14,15]
	if qs.At(at) != "x" {
		t.Error("expected x at position", at)
	}
	if qs.At(at) != "x" {
		t.Error("expected x at position", at)
	}

	qs.Insert(2, "y")
	// deque: 8 9 y 10 11 12 13 14 15 16 17 x 18 19
	// buffer: [16,17,x,18,19,_,_,8,9,y,10,11,12,13,14,15]
	if qs.At(2) != "y" {
		t.Error("expected y at position 2")
	}
	if qs.At(at+1) != "x" {
		t.Error("expected x at position 5")
	}

	qs.Insert(0, "b")
	// deque: b 8 9 y 10 11 12 13 14 15 16 17 x 18 19
	// buffer: [16,17,x,18,19,_,b,8,9,y,10,11,12,13,14,15]
	if qs.Front() != "b" {
		t.Error("expected b inserted at front, got", qs.Front())
	}

	qs.Insert(qs.Len(), "e")
	if qs.Cap() != qs.Len() {
		t.Fatal("Expected full buffer")
	}
	// deque: b 8 9 y 10 11 12 13 14 15 16 17 x 18 19 e
	// buffer: [16,17,x,18,19,e,b,8,9,y,10,11,12,13,14,15]
	for i, x := range []string{"16", "17", "x", "18", "19", "e", "b", "8", "9", "y", "10", "11", "12", "13", "14", "15"} {
		if qs.buf[i] != x {
			t.Error("expected", x, "at buffer position", i)
		}
	}
	for i, x := range []string{"b", "8", "9", "y", "10", "11", "12", "13", "14", "15", "16", "17", "x", "18", "19", "e"} {
		if qs.Front() != x {
			t.Error("expected", x, "at position", i, "got", qs.Front())
		}
		qs.PopFront()
	}
}

func TestRemove(t *testing.T) {
	q := new(Deque[rune])
	for _, x := range "ABCDEFG" {
		q.PushBack(x)
	}

	if q.Remove(4) != 'E' { // ABCDFG
		t.Error("expected E from position 4")
	}

	if q.Remove(2) != 'C' { // ABDFG
		t.Error("expected C at position 2")
	}
	if q.Back() != 'G' {
		t.Error("expected G at back")
	}

	if q.Remove(0) != 'A' { // BDFG
		t.Error("expected to remove A from front")
	}
	if q.Front() != 'B' {
		t.Error("expected G at back")
	}

	if q.Remove(q.Len()-1) != 'G' { // BDF
		t.Error("expected to remove G from back")
	}
	if q.Back() != 'F' {
		t.Error("expected F at back")
	}

	if q.Len() != 3 {
		t.Error("wrong length")
	}
}

func TestSwap(t *testing.T) {
	var q Deque[string]

	q.PushBack("a")
	q.PushBack("b")
	q.PushBack("c")
	q.PushBack("d")
	q.PushBack("e")

	q.Swap(0, 4)
	if q.Front() != "e" {
		t.Fatal("wrong value at front")
	}
	if q.Back() != "a" {
		t.Fatal("wrong value at back")
	}
	q.Swap(3, 1)
	if q.At(1) != "d" {
		t.Fatal("wrong value at index 1")
	}
	if q.At(3) != "b" {
		t.Fatal("wrong value at index 3")
	}
	q.Swap(2, 2)
	if q.At(2) != "c" {
		t.Fatal("wrong value at index 2")
	}

	assertPanics(t, "should panic when removing out of range", func() {
		q.Swap(1, 5)
	})
	assertPanics(t, "should panic when removing out of range", func() {
		q.Swap(5, 1)
	})
}

func TestSetBaseCapAfterAllocation(t *testing.T) {
	const baseCap = 128
	var q Deque[int]
	for i := range 20 {
		q.PushBack(i)
	}
	capacity := q.Cap()
	q.SetBaseCap(baseCap)
	// Setting the base capacity does not resize.
	if q.Cap() != capacity {
		t.Fatalf("Cap() should stay %d, got %d", capacity, q.Cap())
	}
	// The next growth goes straight to the base capacity.
	for q.Len() <= capacity {
		q.PushBack(q.Len())
	}
	if q.Cap() != baseCap {
		t.Fatalf("Cap() should grow to %d, got %d", baseCap, q.Cap())
	}
	for i := range q.Len() {
		if q.At(i) != i {
			t.Fatalf("index %d: got %d, want %d", i, q.At(i), i)
		}
	}
	// Filling to the base capacity does not resize.
	for q.Len() < baseCap {
		q.PushBack(0)
	}
	if q.Cap() != baseCap {
		t.Fatalf("Cap() should stay %d, got %d", baseCap, q.Cap())
	}

	// A smaller base capacity does not shrink an allocated buffer.
	q.SetBaseCap(16)
	if q.Cap() != baseCap {
		t.Fatalf("Cap() should stay %d, got %d", baseCap, q.Cap())
	}

	// An unallocated deque still allocates lazily.
	var empty Deque[int]
	empty.SetBaseCap(baseCap)
	if empty.Cap() != 0 {
		t.Fatalf("Cap() should return 0, got %d", empty.Cap())
	}
}

func TestGrowAndCopyHonorRaisedBaseCap(t *testing.T) {
	const baseCap = 128
	t.Run("Grow", func(t *testing.T) {
		var q Deque[int]
		q.PushBack(7)
		oldCap := q.Cap()
		q.SetBaseCap(baseCap)
		q.Grow(oldCap)
		if q.Cap() != baseCap || q.Len() != 1 || q.Front() != 7 {
			t.Fatalf("after Grow: capacity %d, items %v", q.Cap(), q.AppendToSlice(nil))
		}
	})
	t.Run("CopyInSlice", func(t *testing.T) {
		var q Deque[int]
		q.PushBack(-1)
		items := make([]int, q.Cap()+1)
		for i := range items {
			items[i] = i
		}
		q.SetBaseCap(baseCap)
		q.CopyInSlice(items)
		if q.Cap() != baseCap || !slices.Equal(q.AppendToSlice(nil), items) {
			t.Fatalf("after CopyInSlice: capacity %d, items %v", q.Cap(), q.AppendToSlice(nil))
		}
	})
}

func TestIter(t *testing.T) {
	var q Deque[int]

	for range q.Iter() {
		t.Fatal("iterated when empty")
	}

	q.Grow(50)
	for i := range 50 {
		q.PushBack(i)
	}

	// Front to back.
	var i int
	for item := range q.Iter() {
		if item != i {
			t.Errorf("index %d contains %d", i, item)
		}
		if i == 40 {
			break
		}
		i++
	}

	assertPanics(t, "Iter must panic when deque modified during iteration", func() {
		for item := range q.Iter() {
			if item == 42 {
				q.PushBack(51)
				q.PopFront()
			}
		}
	})

	for i := 50; i < 60; i++ {
		q.PushFront(i)
	}
	items := slices.Sorted(q.Iter())
	if !slices.IsSorted(items) {
		t.Fatal("expected sorted slice")
	}
}

func TestRIter(t *testing.T) {
	var q Deque[int]

	for range q.RIter() {
		t.Fatal("iterated when empty")
	}

	q.Grow(50)
	for i := range 50 {
		q.PushBack(i)
	}

	// Back to front
	i := q.Len() - 1
	for item := range q.RIter() {
		if item != i {
			t.Fatalf("index %d contains %d", i, item)
		}
		if i == 10 {
			break
		}
		i--
	}

	assertPanics(t, "RIter must panic when deque modified during iteration", func() {
		for item := range q.RIter() {
			if item == 42 {
				q.PushBack(51)
				q.PopFront()
			}
		}
	})
}

func TestIterDetectsModification(t *testing.T) {
	const size = 8

	mutations := []struct {
		name   string
		mutate func(q *Deque[int])
	}{
		{"Clear", func(q *Deque[int]) { q.Clear() }},
		{"PushBack", func(q *Deque[int]) { q.PushBack(0) }},
		{"PushFront", func(q *Deque[int]) { q.PushFront(0) }},
		{"PopFront", func(q *Deque[int]) { q.PopFront() }},
		{"PopBack", func(q *Deque[int]) { q.PopBack() }},
		{"Insert", func(q *Deque[int]) { q.Insert(1, 0) }},
		{"Remove", func(q *Deque[int]) { q.Remove(1) }},
		{"Rotate", func(q *Deque[int]) { q.Rotate(1) }},
		{"CopyInSlice", func(q *Deque[int]) {
			q.CopyInSlice(make([]int, size-1))
		}},
		{"Copy", func(q *Deque[int]) {
			var src Deque[int]
			src.CopyInSlice(make([]int, size-1))
			q.Copy(src)
		}},
		{"IterPopFront", func(q *Deque[int]) {
			for range q.IterPopFront() {
				break
			}
		}},
		{"IterPopBack", func(q *Deque[int]) {
			for range q.IterPopBack() {
				break
			}
		}},
	}
	iters := []struct {
		name string
		seq  func(q *Deque[int]) iter.Seq[int]
	}{
		{"Iter", (*Deque[int]).Iter},
		{"RIter", (*Deque[int]).RIter},
	}

	for _, it := range iters {
		for _, m := range mutations {
			t.Run(it.name+"/"+m.name, func(t *testing.T) {
				var q Deque[int]
				for i := range size {
					q.PushBack(i)
				}
				seen := 0
				assertPanics(t, "must detect modification", func() {
					for range it.seq(&q) {
						seen++
						if seen == 1 {
							m.mutate(&q)
						}
					}
				})
				if seen != 1 {
					t.Fatalf("yielded %d items, want 1", seen)
				}
			})

			// No item is read after the last one, so a change made while
			// handling it does not panic.
			t.Run(it.name+"/last/"+m.name, func(t *testing.T) {
				var q Deque[int]
				for i := range size {
					q.PushBack(i)
				}
				seen := 0
				for range it.seq(&q) {
					seen++
					if seen == size {
						m.mutate(&q)
					}
				}
				if seen != size {
					t.Fatalf("yielded %d items, want %d", seen, size)
				}
			})
		}
	}
}

func TestIterDetectsClearFull(t *testing.T) {
	// A full deque with head at 0 has head == tail == 0, the same as after
	// Clear, so head and tail alone cannot tell them apart.
	for _, size := range []int{16, 32} {
		var q Deque[int]
		for i := range size {
			q.PushBack(i)
		}
		assertPanics(t, "Iter must detect Clear", func() {
			for range q.Iter() {
				q.Clear()
			}
		})

		q = Deque[int]{}
		for i := range size {
			q.PushBack(i)
		}
		assertPanics(t, "RIter must detect Clear", func() {
			for range q.RIter() {
				q.Clear()
			}
		})
	}
}

func TestIterSingleItemClear(t *testing.T) {
	var q Deque[int]
	q.PushBack(1)
	for range q.Iter() {
		q.Clear()
	}
	if q.Len() != 0 {
		t.Fatalf("expected empty deque, got length %d", q.Len())
	}

	q.PushBack(1)
	for range q.RIter() {
		q.Clear()
	}
	if q.Len() != 0 {
		t.Fatalf("expected empty deque, got length %d", q.Len())
	}
}

func TestIterAllowsReplacingItems(t *testing.T) {
	var q Deque[int]
	for i := range 8 {
		q.PushBack(i)
	}

	// Set and Swap do not change which positions hold items, so they are
	// safe during iteration, and visited items see the updated values.
	i := 0
	for range q.Iter() {
		q.Set(i, 100+i)
		i++
	}
	for i := range q.Len() {
		if q.At(i) != 100+i {
			t.Fatalf("index %d contains %d", i, q.At(i))
		}
	}

	var last int
	for item := range q.RIter() {
		q.Swap(0, q.Len()-1)
		last = item
	}
	if last == 0 {
		t.Fatal("RIter did not yield items")
	}
}

func TestIterAllowsSameState(t *testing.T) {
	const size = 8

	mutations := []struct {
		name   string
		mutate func(q *Deque[int])
	}{
		{"Grow", func(q *Deque[int]) { q.Grow(1000) }},
		{"ClearRefill", func(q *Deque[int]) {
			q.Clear()
			for i := range size {
				q.PushBack(i)
			}
		}},
		{"PushBackPopBack", func(q *Deque[int]) {
			q.PushBack(0)
			q.PopBack()
		}},
		{"PushFrontPopFront", func(q *Deque[int]) {
			q.PushFront(0)
			q.PopFront()
		}},
	}

	for _, m := range mutations {
		t.Run(m.name, func(t *testing.T) {
			var q Deque[int]
			for i := range size {
				q.PushBack(i)
			}
			var seen int
			for range q.Iter() {
				m.mutate(&q)
				seen++
			}
			for range q.RIter() {
				m.mutate(&q)
				seen++
			}
			if seen != 2*size {
				t.Fatalf("yielded %d items, want %d", seen, 2*size)
			}
		})
	}

	// A push on a full deque reallocates, so the pop does not restore it.
	var q Deque[int]
	for i := range minCapacity {
		q.PushBack(i)
	}
	assertPanics(t, "must detect reallocation", func() {
		for range q.Iter() {
			q.PushBack(0)
			q.PopBack()
		}
	})
}

func TestCopyRetainsBuffer(t *testing.T) {
	var q Deque[int]
	q.Grow(64)
	c := q.Cap()
	q.PushBack(1)
	q.CopyInSlice([]int{2, 3})
	if q.Cap() != c {
		t.Fatalf("CopyInSlice changed capacity from %d to %d", c, q.Cap())
	}
	if q.Len() != 2 || q.At(0) != 2 || q.At(1) != 3 {
		t.Fatal("CopyInSlice copied wrong contents")
	}

	var src Deque[int]
	src.PushBack(4)
	q.Copy(src)
	if q.Cap() != c {
		t.Fatalf("Copy changed capacity from %d to %d", c, q.Cap())
	}
	if q.Len() != 1 || q.Front() != 4 {
		t.Fatal("Copy copied wrong contents")
	}
}

func TestIterModifyAfterBreak(t *testing.T) {
	var q Deque[int]
	for i := range 8 {
		q.PushBack(i)
	}

	for range q.Iter() {
		q.PushBack(0)
		break
	}
	for range q.RIter() {
		q.PushBack(0)
		break
	}
	if q.Len() != 10 {
		t.Fatalf("expected length 10, got %d", q.Len())
	}
}

func TestIterNil(t *testing.T) {
	var q *Deque[int]
	for range q.Iter() {
		t.Fatal("Iter yielded from nil deque")
	}
	for range q.RIter() {
		t.Fatal("RIter yielded from nil deque")
	}
}

func TestIterPopBack(t *testing.T) {
	const (
		baseCap = 32
		size    = baseCap * 5
	)
	var q Deque[int]
	q.SetBaseCap(baseCap)

	for i := range q.IterPopBack() {
		t.Fatalf("popped %d when nothing to pop", i)
	}

	q.Grow(size)
	for i := range size {
		q.PushBack(i)
	}

	last := q.Front()
	var removed, lastRm int
	for i := range q.IterPopBack() {
		removed++
		lastRm = i
	}

	if last != lastRm {
		t.Fatal("did not expose expected item list")
	}
	if removed != size {
		t.Fatal("wrong removed count")
	}
	if lastRm != 0 {
		t.Fatal("wrong last item removed")
	}
	if q.Len() != 0 {
		t.Error("q.Len() =", q.Len(), "expected 0")
	}
	if q.Cap() != baseCap {
		t.Error("capacity should return to configured base capacity")
	}

	q.Grow(size)
	for i := range size {
		q.PushBack(i)
	}
	last = q.Front()
	removed = 0
	for i := range q.IterPopBack() {
		removed++
		lastRm = i
	}
	if last != lastRm {
		t.Fatal("did not expose expected item list")
	}
	if removed != size {
		t.Fatal("wrong removed count, got", removed, " expected", size)
	}
	if q.Len() != 0 {
		t.Error("q.Len() =", q.Len(), "expected 0")
	}
	for range q.IterPopBack() {
		t.Fatal("iteration with 0 items")
	}

	for i := range 5 {
		q.PushBack(i)
	}
	c := q.Cap()
	removed = 0
	for range q.IterPopBack() {
		removed++
	}
	if removed != 5 {
		t.Fatal("wrong removed count")
	}
	if q.Cap() != c {
		t.Fatal("unexpected capacity change")
	}

	for i := range 65 {
		q.PushBack(i)
	}
	c = q.Cap()
	removed = 0
	for range q.IterPopBack() {
		removed++
		if removed == 3 {
			break
		}
	}
	if q.Cap() != c {
		t.Fatal("unexpected capacity change")
	}
}

func TestIterPopFront(t *testing.T) {
	const (
		baseCap = 32
		size    = baseCap * 5
	)
	var q Deque[int]
	q.SetBaseCap(baseCap)

	q.Grow(size)
	for i := range size {
		q.PushBack(i)
	}
	last := q.Back()
	var lastRm, removed int
	for i := range q.IterPopFront() {
		removed++
		lastRm = i
	}
	if last != lastRm {
		t.Fatal("did not expose expected item list")
	}
	if removed != size {
		t.Fatal("wrong removed count")
	}
	if lastRm != size-1 {
		t.Fatal("wrong last item removed")
	}
	if q.Len() != 0 {
		t.Error("q.Len() =", q.Len(), "expected 0")
	}
	if q.Cap() != baseCap {
		t.Error("capacity should return to configured base capacity")
	}

	for range q.IterPopFront() {
		t.Fatal("iteration with 0 items")
	}

	for i := range 5 {
		q.PushBack(i)
	}
	c := q.Cap()
	removed = 0
	for range q.IterPopFront() {
		removed++
	}
	if removed != 5 {
		t.Fatal("wrong removed count")
	}
	if q.Cap() != c {
		t.Fatal("unexpected capacity change")
	}

	for i := range 65 {
		q.PushBack(i)
	}
	c = q.Cap()
	removed = 0
	for range q.IterPopFront() {
		removed++
		if removed == 3 {
			break
		}
	}

	for range q.IterPopFront() {
		if q.Len() == 32 {
			break
		}
	}
	if q.Cap() == c {
		t.Fatal("expected capacity change")
	}

	// Force resizing up from min capacity to meet storage needs for resize.
	q.SetBaseCap(16)
	for i := range 65 {
		q.PushBack(i)
	}
	for range q.IterPopFront() {
		if q.Len() == 17 {
			break
		}
	}
	if q.Cap() != 32 {
		t.Fatal("expected capacity to be 32 (next 2^n above q.Len())")
	}
}

func TestFrontBackOutOfRangePanics(t *testing.T) {
	const msg = "should panic when peeking empty queue"
	var q Deque[int]
	assertPanics(t, msg, func() {
		q.Front()
	})
	assertPanics(t, msg, func() {
		q.Back()
	})

	q.PushBack(1)
	q.PopFront()

	assertPanics(t, msg, func() {
		q.Front()
	})
	assertPanics(t, msg, func() {
		q.Back()
	})
}

func TestPopFrontOutOfRangePanics(t *testing.T) {
	var q Deque[int]

	assertPanics(t, "should panic when removing empty queue", func() {
		q.PopFront()
	})

	q.PushBack(1)
	q.PopFront()

	assertPanics(t, "should panic when removing emptied queue", func() {
		q.PopFront()
	})
}

func TestPopBackOutOfRangePanics(t *testing.T) {
	var q Deque[int]

	assertPanics(t, "should panic when removing empty queue", func() {
		q.PopBack()
	})

	q.PushBack(1)
	q.PopBack()

	assertPanics(t, "should panic when removing emptied queue", func() {
		q.PopBack()
	})
}

func TestAtOutOfRangePanics(t *testing.T) {
	var q Deque[int]

	q.PushBack(1)
	q.PushBack(2)
	q.PushBack(3)

	assertPanics(t, "should panic when negative index", func() {
		q.At(-4)
	})

	assertPanics(t, "should panic when index greater than length", func() {
		q.At(4)
	})
}

func TestSetOutOfRangePanics(t *testing.T) {
	var q Deque[int]

	q.PushBack(1)
	q.PushBack(2)
	q.PushBack(3)

	assertPanics(t, "should panic when negative index", func() {
		q.Set(-4, 1)
	})

	assertPanics(t, "should panic when index greater than length", func() {
		q.Set(4, 1)
	})
}

func TestInsertOutOfRangePanics(t *testing.T) {
	q := new(Deque[string])

	q.Insert(1, "A")
	if q.Front() != "A" {
		t.Fatal("expected A at front")
	}
	if q.Back() != "A" {
		t.Fatal("expected A at back")
	}

	q.Insert(-1, "B")
	if q.Front() != "B" {
		t.Fatal("expected B at front")
	}

	q.Insert(999, "C")
	if q.Back() != "C" {
		t.Fatal("expected C at back")
	}
}

func TestRemoveOutOfRangePanics(t *testing.T) {
	q := new(Deque[string])

	assertPanics(t, "should panic when removing from empty queue", func() {
		q.Remove(0)
	})

	q.PushBack("A")

	assertPanics(t, "should panic when removing at negative index", func() {
		q.Remove(-1)
	})

	assertPanics(t, "should panic when removing out of range", func() {
		q.Remove(1)
	})
}

func TestSetMBaseapacity(t *testing.T) {
	var q Deque[string]
	q.SetBaseCap(200)
	q.PushBack("A")
	if q.minCap != 256 {
		t.Fatal("wrong minimum capacity")
	}
	if q.Cap() != 256 {
		t.Fatal("wrong buffer size")
	}
	q.PopBack()
	if q.minCap != 256 {
		t.Fatal("wrong minimum capacity")
	}
	if q.Cap() != 256 {
		t.Fatal("wrong buffer size")
	}
	q.SetBaseCap(0)
	if q.minCap != minCapacity {
		t.Fatal("wrong minimum capacity")
	}
}

func TestCopyInSliceCopyOutSlice(t *testing.T) {
	var q Deque[int]

	out := make([]int, 5)
	n := q.CopyOutSlice(out)
	if n != 0 {
		t.Fatal("expected nothing replaced")
	}
	content1 := []int{1, 2, 3}
	q.CopyInSlice(content1)
	if q.Front() != 1 {
		t.Fatal("wrong value for Front")
	}
	if q.Back() != 3 {
		t.Fatal("wrong value for Back")
	}

	n = q.CopyOutSlice(out)
	if !slices.Equal(content1, out[:n]) {
		t.Fatal("did not get expected previous content, got:", out[:n])
	}
	content2 := []int{4, 5}
	q.CopyInSlice(content2)
	if q.Len() != len(content2) {
		t.Fatalf("q should have %d items", len(content2))
	}
	for i, v := range content2 {
		if q.At(i) != v {
			t.Fatal("unexpected content after replace")
		}
	}

	n = q.CopyOutSlice(out)
	if !slices.Equal(content2, out[:n]) {
		t.Fatal("did not get expected previous content, got:", out[:n])
	}
	content3 := []int{6, 7, 8, 9, 10, 11, 12}
	q.CopyInSlice(content3)
	if q.Len() != len(content3) {
		t.Fatalf("q should have %d items", len(content3))
	}
	for i, v := range content3 {
		if q.At(i) != v {
			t.Fatal("unexpected content after replace")
		}
	}

	n = q.CopyOutSlice(out)
	if n != len(out) {
		t.Fatalf("expected %d replaced items", len(out))
	}
	if !slices.Equal(content3[:n], out) {
		t.Fatal("did not get expected previous content, got:", out)
	}
	q.CopyInSlice(nil)
	if q.Len() != 0 {
		t.Fatal("q should have 0 items")
	}

	n = q.CopyOutSlice(out)
	if n != 0 {
		t.Fatal("expected 0 replaced items")
	}
	content4 := []int{13, 14}
	q.CopyInSlice(content4)
	if q.Len() != len(content4) {
		t.Fatalf("q should have %d items", len(content4))
	}

	n = q.CopyOutSlice(nil)
	if n != 0 {
		t.Fatal("expected 0 replaced items")
	}
	if q.Len() != len(content4) {
		t.Fatalf("q should have %d items", len(content4))
	}

	q.Clear()
	cap := q.Cap()
	content5 := make([]int, 0, cap+cap/2)
	for i := range cap {
		q.PushBack(i)
		content5 = append(content5, 200)
	}
	for i := 0; i < cap/2; i++ {
		q.PopFront()
		q.PushBack(i + 100)
		content5 = append(content5, 200)
	}

	buf := make([]int, q.Len()*2)
	n = q.CopyOutSlice(buf)
	if buf[0] != q.Front() {
		t.Fatal("wrong first element in output")
	}
	if buf[n-1] != q.At(n-1) {
		t.Fatal("wrong last element in output")
	}

	first := q.Front()
	last := q.At(len(out) - 1)
	n = q.CopyOutSlice(out)
	if n != len(out) {
		t.Fatalf("expected %d replaced items", len(out))
	}
	if out[0] != first {
		t.Fatalf("expected previous[0] to be %d, got %d", first, out[0])
	}
	if out[len(out)-1] != last {
		t.Fatalf("expected last previous to be %d, got %d", last, out[len(out)-1])
	}

	q.CopyInSlice(content5)
	if q.Len() != len(content5) {
		t.Fatalf("q should have %d items", len(content5))
	}
	for i, v := range content5 {
		if q.At(i) != v {
			t.Fatal("unexpected content after replace")
		}
	}
}

func TestAppendToSlice(t *testing.T) {
	var q Deque[int]
	content := []int{1, 2, 3}
	q.CopyInSlice(content)

	out := q.AppendToSlice(nil)
	if !slices.Equal(content, out) {
		t.Fatal("did not get expected content")
	}

	out = q.AppendToSlice(out)
	if len(out) != 2*len(content) {
		t.Fatal("wrong output length")
	}
	if !slices.Equal(content, out[:len(content)]) {
		t.Fatal("did not get expected content at start of out")
	}
	if !slices.Equal(content, out[len(content):]) {
		t.Fatal("did not get expected content at end of out")
	}

	q.Clear()
	for i := 0; i < q.Cap(); i++ {
		q.PushBack(i)
	}
	for i := 0; i < q.Cap()/2; i++ {
		q.PopFront()
		q.PushBack(i + 100)
	}

	out = q.AppendToSlice(out[:0])
	if len(out) != q.Len() {
		t.Fatal("wrong output length")
	}
	if out[0] != q.Front() {
		t.Fatal("wrong first element")
	}
	if out[len(out)-1] != q.Back() {
		t.Fatal("wrong last element")
	}

	q.Clear()
	newOut := q.AppendToSlice(out)
	if !slices.Equal(out, newOut) {
		t.Fatal("expected same slice returned")
	}
}

func TestCopyClearsUnusedSlots(t *testing.T) {
	for head := range minCapacity {
		for size := 1; size <= minCapacity; size++ {
			for n := 0; n <= minCapacity; n++ {
				var q Deque[*int]
				q.Grow(minCapacity)
				q.head, q.tail = head, head
				for i := range size {
					q.PushBack(&i)
				}
				q.CopyInSlice(make([]*int, n))
				for i, p := range q.buf {
					if p != nil {
						t.Fatalf("head %d size %d copied %d retained slot %d", head, size, n, i)
					}
				}
			}
		}
	}
}

func BenchmarkCopyReuse(b *testing.B) {
	var src, dst Deque[int]
	src.CopyInSlice(make([]int, 12000))
	dst.Grow(src.Len())
	b.ResetTimer()
	for range b.N {
		dst.Copy(src)
	}
}

func TestCopy(t *testing.T) {
	var a, b Deque[int]

	n := b.Copy(a)
	if n != 0 {
		t.Fatal("expected nothing copied")
	}

	content1 := []int{1, 2, 3}
	a.CopyInSlice(content1)

	n = b.Copy(a)
	if n != a.Len() {
		t.Fatal("Copy returned wrong length")
	}
	if !equalInt(a, b) {
		t.Fatal("different contents after copy")
	}

	a.PopFront()
	a.PopBack()
	n = b.Copy(a)
	if n != a.Len() {
		t.Fatal("Copy returned wrong length")
	}
	if !equalInt(a, b) {
		t.Fatal("different contents after copy")
	}

	a.Clear()
	n = b.Copy(a)
	if n != 0 {
		t.Fatal("expected nothing copied")
	}
	if b.Len() != 0 {
		t.Fatal("Destination should be empty")
	}
}

func TestCopyZeroSizedElements(t *testing.T) {
	var src, dst Deque[struct{}]
	src.CopyInSlice(make([]struct{}, 20))
	dst.PushBack(struct{}{})

	if n := dst.Copy(src); n != src.Len() || dst.Len() != src.Len() {
		t.Fatalf("Copy returned %d and set length to %d, want both %d", n, dst.Len(), src.Len())
	}
}

func TestCopySelf(t *testing.T) {
	for _, size := range []int{0, 1, 10, 16, 20, 33, 7} {
		var q Deque[int]
		for i := range size {
			q.PushBack(i)
		}
		q.Rotate(3)
		want := q.AppendToSlice(nil)
		if n := q.Copy(q); n != size {
			t.Fatalf("Copy returned %d, want %d", n, size)
		}
		for i, value := range want {
			if q.At(i) != value {
				t.Fatalf("size %d, index %d: got %d, want %d", size, i, q.At(i), value)
			}
		}
	}
}

func TestCopySharedBuffer(t *testing.T) {
	mutations := []struct {
		name   string
		mutate func(q *Deque[int])
	}{
		{"PushBack", func(q *Deque[int]) { q.PushBack(100) }},
		{"PushFront", func(q *Deque[int]) { q.PushFront(100) }},
		{"PushBoth", func(q *Deque[int]) {
			q.PushFront(100)
			q.PushBack(101)
		}},
	}
	for _, m := range mutations {
		t.Run(m.name, func(t *testing.T) {
			var q Deque[int]
			for i := range 10 {
				q.PushBack(i)
			}
			q.Rotate(3)
			// A struct copy shares the buffer of q.
			snap := q
			want := snap.AppendToSlice(nil)
			m.mutate(&q)
			if n := q.Copy(snap); n != len(want) {
				t.Fatalf("Copy returned %d, want %d", n, len(want))
			}
			if got := q.AppendToSlice(nil); !slices.Equal(got, want) {
				t.Fatalf("got %v, want %v", got, want)
			}
		})
	}
}

func TestClearAndPushBack(t *testing.T) {
	q := &Deque[int]{}
	in := make([]int, minCapacity)
	q.Clear()
	for i := range in {
		q.PushBack(in[i])
	}
	q.PopFront()
	q.PushBack(17)
}

func TestCopyPanic(t *testing.T) {
	var q1, q2 Deque[int]
	in := make([]int, minCapacity)
	q1.CopyInSlice(in)
	q2.Copy(q1)
	q2.PopFront()
	q2.PushBack(17)
}

func TestCopyInSlicePanic(t *testing.T) {
	var q Deque[int]
	in := make([]int, minCapacity)
	q.CopyInSlice(in)
	q.PopFront()
	q.PushBack(17)
}

func TestShrinkToFitPanic(t *testing.T) {
	var q Deque[int]
	for range 33 {
		q.PushBack(0)
	}
	i := 0
	for range q.IterPopFront() {
		i++
		if i == 17 {
			break
		}
	}
	q.PopFront()
	q.PushBack(0)
}

func TestPopFrontPanic(t *testing.T) {
	var q Deque[int]
	for range 33 {
		q.PushBack(0)
	}
	for range 17 {
		q.PopFront()
	}
	q.PopFront()
	q.PushBack(0)
}

func assertPanics(t *testing.T, name string, f func()) {
	t.Helper()
	defer func() {
		t.Helper()
		if r := recover(); r == nil {
			t.Errorf("%s: didn't panic as expected", name)
		}
	}()

	f()
}

func BenchmarkPushFront(b *testing.B) {
	var q Deque[int]
	for b.Loop() {
		q.PushFront(1)
	}
}

func BenchmarkPushBack(b *testing.B) {
	var q Deque[int]
	for b.Loop() {
		q.PushBack(1)
	}
}

func BenchmarkSerial(b *testing.B) {
	var q Deque[int]
	for i := 0; i < b.N; i++ {
		q.PushBack(i)
	}
	for i := 0; i < b.N; i++ {
		q.PopFront()
	}
}

func BenchmarkSerialReverse(b *testing.B) {
	var q Deque[int]
	for i := 0; i < b.N; i++ {
		q.PushFront(i)
	}
	for i := 0; i < b.N; i++ {
		q.PopBack()
	}
}

func BenchmarkAppendToSlice(b *testing.B) {
	var q Deque[int]
	q.SetBaseCap(1024)
	for i := range 1024 {
		q.PushBack(i)
	}
	b.ReportAllocs()
	for b.Loop() {
		_ = q.AppendToSlice(nil)
	}
}

// BenchmarkAppendSeq benchmarks stdlib code that is functionally equivalent to
// AppendToSlice.
func BenchmarkAppendSeq(b *testing.B) {
	var q Deque[int]
	q.SetBaseCap(1024)
	for i := range 1024 {
		q.PushBack(i)
	}
	b.ReportAllocs()
	for b.Loop() {
		var out []int
		_ = slices.AppendSeq(slices.Grow(out, q.Len()), q.Iter())
	}
}

func BenchmarkAppendToSliceWrapped(b *testing.B) {
	var q Deque[int]
	q.SetBaseCap(1024)
	for i := range 1024 {
		q.PushBack(i)
	}
	q.Rotate(q.Len() / 2)
	b.ReportAllocs()
	for b.Loop() {
		_ = q.AppendToSlice(nil)
	}
}

func BenchmarkRotate(b *testing.B) {
	q := new(Deque[int])
	q.SetBaseCap(1024)
	for i := range 1023 {
		q.PushBack(i)
	}
	for b.Loop() {
		q.Rotate(q.Len() / 2)
	}
}

func BenchmarkRotateNearFullTurn(b *testing.B) {
	for _, size := range []int{1023, 16383} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			var q Deque[int]
			for i := range size {
				q.PushBack(i)
			}
			b.ResetTimer()
			for b.Loop() {
				q.Rotate(size - 1)
			}
		})
	}
}

func BenchmarkInsert(b *testing.B) {
	q := new(Deque[int])
	q.SetBaseCap(1024)
	for i := range 1024 {
		q.PushBack(i)
	}
	loc := q.Len() / 2
	for b.Loop() {
		q.Insert(loc, q.PopBack())
	}
}

func BenchmarkRemove(b *testing.B) {
	q := new(Deque[int])
	q.SetBaseCap(1024)
	for i := range 1024 {
		q.PushBack(i)
	}
	loc := q.Len() / 2
	for b.Loop() {
		q.PushBack(q.Remove(loc))
	}
}

func BenchmarkYoyo(b *testing.B) {
	var q Deque[int]
	for b.Loop() {
		for j := range 65536 {
			q.PushBack(j)
		}
		for range 65536 {
			q.PopFront()
		}
	}
}

func BenchmarkYoyoFixed(b *testing.B) {
	var q Deque[int]
	for b.Loop() {
		for j := range 65536 {
			q.PushBack(j)
		}
		for range 65536 {
			q.PopFront()
		}
	}
}

func BenchmarkClearContiguous(b *testing.B) {
	var src Deque[int]
	for i := range 1<<15 + 1<<14 {
		src.PushBack(i)
	}
	for b.Loop() {
		q := src
		q.buf = slices.Clone(q.buf)
		q.Clear()
	}
}

func BenchmarkClearSplit(b *testing.B) {
	var src Deque[int]
	for i := range 1<<15 + 1<<14 {
		src.PushFront(i)
	}
	for b.Loop() {
		q := src
		q.buf = slices.Clone(q.buf)
		q.Clear()
	}
}

func equalInt(a, b Deque[int]) bool {
	if a.Len() != b.Len() {
		return false
	}
	for i := 0; i < a.Len(); i++ {
		if a.At(i) != b.At(i) {
			return false
		}
	}
	return true
}
