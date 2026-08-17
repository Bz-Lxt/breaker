package breaker_test

import (
	"sync"
	"testing"
	"time"

	"github.com/Bz-Lxt/breaker"
)

func TestReconcileParallelFailureCount(t *testing.T) {
	b, err := breaker.New(1000, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	const n = 200
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			<-start
			b.Record(false)
		}()
	}
	close(start)
	wg.Wait()
	if b.State() != "closed" {
		t.Fatalf("state=%s", b.State())
	}
	if b.Failures() != n {
		t.Fatalf("failures=%d want %d", b.Failures(), n)
	}
}
