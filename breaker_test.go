package breaker

import (
	"errors"
	"sync"
	"testing"
	"time"
)

type fakeClock struct {
	now time.Time
}

func (c *fakeClock) Now() time.Time { return c.now }

func cstNow() time.Time {
	return time.Date(2026, 8, 17, 12, 0, 0, 0, time.FixedZone("CST", 8*3600))
}

func TestNewInvalidConfig(t *testing.T) {
	_, err := New(0, time.Second)
	if !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("want ErrInvalidConfig, got %v", err)
	}
	_, err = New(1, 0)
	if !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("want ErrInvalidConfig, got %v", err)
	}
}

func TestTripsAfterThreshold(t *testing.T) {
	clk := &fakeClock{now: cstNow()}
	b, err := NewWithClock(2, time.Second, clk)
	if err != nil {
		t.Fatal(err)
	}
	if b.State() != "closed" {
		t.Fatalf("state=%s", b.State())
	}
	b.Record(false)
	if b.State() != "closed" || !b.Allow() {
		t.Fatalf("first failure should stay closed")
	}
	b.Record(false)
	if b.State() != "open" {
		t.Fatalf("state=%s", b.State())
	}
	if b.Allow() {
		t.Fatal("open should deny")
	}
}

func TestCooldownThenHalfThenClose(t *testing.T) {
	clk := &fakeClock{now: cstNow()}
	b, err := NewWithClock(2, time.Second, clk)
	if err != nil {
		t.Fatal(err)
	}
	b.Record(false)
	b.Record(false)
	clk.now = clk.now.Add(time.Second)
	if !b.Allow() {
		t.Fatal("cooldown elapsed should allow")
	}
	if b.State() != "half" {
		t.Fatalf("state=%s", b.State())
	}
	b.Record(true)
	if b.State() != "closed" {
		t.Fatalf("state=%s", b.State())
	}
	if !b.Allow() {
		t.Fatal("closed should allow")
	}
}

func TestSuccessClearsFailures(t *testing.T) {
	clk := &fakeClock{now: cstNow()}
	b, err := NewWithClock(2, time.Second, clk)
	if err != nil {
		t.Fatal(err)
	}
	b.Record(false)
	b.Record(true)
	b.Record(false)
	if b.State() != "closed" {
		t.Fatalf("state=%s", b.State())
	}
}

func TestHalfFailureReopens(t *testing.T) {
	clk := &fakeClock{now: cstNow()}
	b, err := NewWithClock(2, time.Second, clk)
	if err != nil {
		t.Fatal(err)
	}
	b.Record(false)
	b.Record(false)
	clk.now = clk.now.Add(time.Second)
	if !b.Allow() {
		t.Fatal("want half allow")
	}
	b.Record(false)
	if b.State() != "open" || b.Allow() {
		t.Fatalf("half failure should open, state=%s", b.State())
	}
}

func TestConcurrentRecord(t *testing.T) {
	clk := &fakeClock{now: cstNow()}
	b, err := NewWithClock(20, time.Second, clk)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			b.Record(false)
		}()
	}
	wg.Wait()
	if b.State() != "open" {
		t.Fatalf("state=%s", b.State())
	}
}
