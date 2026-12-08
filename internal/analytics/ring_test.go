package analytics

import (
	"testing"

	"github.com/Alex-UU-port/goAnalytics/internal/model"
)

func TestRingPushAndLen(t *testing.T) {
	r := NewRing(3)
	if r.Len() != 0 {
		t.Fatalf("пустой буфер: Len()=%d, хотим 0", r.Len())
	}

	r.Push(model.Event{Timestamp: 1})
	r.Push(model.Event{Timestamp: 2})
	if r.Len() != 2 {
		t.Fatalf("после 2 push: Len()=%d, хотим 2", r.Len())
	}

	r.Push(model.Event{Timestamp: 3})
	r.Push(model.Event{Timestamp: 4}) // переполнение: 1 должен вытесниться
	if r.Len() != 3 {
		t.Fatalf("после переполнения: Len()=%d, хотим 3", r.Len())
	}

	got := r.Values()
	want := []int64{2, 3, 4}
	if len(got) != len(want) {
		t.Fatalf("Values() вернул %d элементов, хотим %d", len(got), len(want))
	}
	for i, ts := range want {
		if got[i].Timestamp != ts {
			t.Errorf("Values()[%d].Timestamp=%d, хотим %d", i, got[i].Timestamp, ts)
		}
	}
}

func TestRingValuesEmpty(t *testing.T) {
	r := NewRing(5)
	if got := r.Values(); len(got) != 0 {
		t.Fatalf("Values() на пустом буфере вернул %d элементов, хотим 0", len(got))
	}
}

func TestRingPanicOnZeroSize(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("NewRing(0) должен паниковать")
		}
	}()
	NewRing(0)
}
