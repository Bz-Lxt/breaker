package breaker_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Bz-Lxt/breaker"
)

func TestAllowContextCanceled(t *testing.T) {
	b, err := breaker.New(3, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	ok, err := b.AllowContext(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("want context.Canceled, got ok=%v err=%v", ok, err)
	}
	if ok {
		t.Fatal("canceled call must not be allowed")
	}
}
