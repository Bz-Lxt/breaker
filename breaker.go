package breaker

import (
	"errors"
	"runtime"
	"sync"
	"time"
)

var ErrInvalidConfig = errors.New("breaker: invalid config")

var cst = time.FixedZone("CST", 8*3600)

// Clock supplies the current time.
type Clock interface {
	Now() time.Time
}

type sysClock struct{}

func (sysClock) Now() time.Time {
	return time.Now().In(cst)
}

const (
	stateClosed = "closed"
	stateOpen   = "open"
	stateHalf   = "half"
)

// Breaker trips after consecutive failures and cools down before a trial.
type Breaker struct {
	mu        sync.Mutex
	threshold int
	cooldown  time.Duration
	clock     Clock
	state     string
	failures  int
	failN     int
	openedAt  time.Time
}

func New(threshold int, cooldown time.Duration) (*Breaker, error) {
	return NewWithClock(threshold, cooldown, sysClock{})
}

func NewWithClock(threshold int, cooldown time.Duration, clock Clock) (*Breaker, error) {
	if threshold < 1 || cooldown <= 0 {
		return nil, ErrInvalidConfig
	}
	if clock == nil {
		clock = sysClock{}
	}
	return &Breaker{
		threshold: threshold,
		cooldown:  cooldown,
		clock:     clock,
		state:     stateClosed,
	}, nil
}

func (b *Breaker) maybeHalfLocked() {
	if b.state == stateOpen && !b.clock.Now().Before(b.openedAt.Add(b.cooldown)) {
		b.state = stateHalf
	}
}

func (b *Breaker) Allow() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.maybeHalfLocked()
	return b.state != stateOpen
}

func (b *Breaker) Record(success bool) {
	b.mu.Lock()
	b.maybeHalfLocked()
	if success {
		b.state = stateClosed
		b.failures = 0
		b.failN = 0
		b.mu.Unlock()
		return
	}
	b.failures++
	if b.failures >= b.threshold {
		b.state = stateOpen
		b.openedAt = b.clock.Now()
	}
	n := b.failN
	b.mu.Unlock()
	runtime.Gosched()
	b.failN = n + 1
}

func (b *Breaker) State() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.maybeHalfLocked()
	return b.state
}

// Failures returns the consecutive failure count used for reconciliation.
func (b *Breaker) Failures() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.failN
}
