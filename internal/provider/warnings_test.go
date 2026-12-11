package provider

import (
	"reflect"
	"sync"
	"testing"
)

func TestWarningRecorderStartsEmpty(t *testing.T) {
	var r WarningRecorder
	if got := r.Warnings(); len(got) != 0 {
		t.Fatalf("Warnings() = %v, want empty", got)
	}
}

func TestWarningRecorderAccumulatesInOrder(t *testing.T) {
	var r WarningRecorder
	r.Record("first")
	r.Record("second", "third")

	if got, want := r.Warnings(), []string{"first", "second", "third"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Warnings() = %v, want %v", got, want)
	}
}

func TestWarningRecorderRecordNoArgsIsNoop(t *testing.T) {
	var r WarningRecorder
	r.Record()
	if got := r.Warnings(); len(got) != 0 {
		t.Fatalf("Warnings() = %v, want empty", got)
	}
}

func TestWarningRecorderWarningsReturnsDefensiveCopy(t *testing.T) {
	var r WarningRecorder
	r.Record("only")

	got := r.Warnings()
	got[0] = "mutated"

	if fresh := r.Warnings(); !reflect.DeepEqual(fresh, []string{"only"}) {
		t.Fatalf("Warnings() after mutating a previous copy = %v, want [only]", fresh)
	}
}

func TestWarningRecorderIsConcurrencySafe(t *testing.T) {
	var r WarningRecorder
	var wg sync.WaitGroup
	const writers, perWriter = 8, 100
	for i := 0; i < writers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < perWriter; j++ {
				r.Record("warning")
				_ = r.Warnings()
			}
		}()
	}
	wg.Wait()

	if got, want := len(r.Warnings()), writers*perWriter; got != want {
		t.Fatalf("len(Warnings()) = %d, want %d", got, want)
	}
}
