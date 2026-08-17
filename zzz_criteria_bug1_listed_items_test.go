package breaker_test

import (
	"testing"
	"time"

	"github.com/Bz-Lxt/breaker"
)

func TestListedItemsDoNotAliasAcrossCalls(t *testing.T) {
	b, err := breaker.New(2, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	b.Record(false)
	b.Record(false)
	first := b.History()
	second := b.History()
	if len(first) < 2 {
		t.Fatalf("got %v", first)
	}
	first[0] = "mutated"
	if second[0] == "mutated" {
		t.Fatalf("caller edit leaked into the other listing: %v", second)
	}
}
