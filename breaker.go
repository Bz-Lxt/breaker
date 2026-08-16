package breaker

import (
	"errors"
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
	openedAt  time.Time
	history   []string
	scratch   []string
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
		history:   []string{stateClosed},
	}, nil
}

func (b *Breaker) setStateLocked(state string) {
	if b.state == state {
		return
	}
	b.state = state
	b.history = append(b.history, state)
}

func (b *Breaker) maybeHalfLocked() {
	if b.state == stateOpen && !b.clock.Now().Before(b.openedAt.Add(b.cooldown)) {
		b.setStateLocked(stateHalf)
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
	defer b.mu.Unlock()
	b.maybeHalfLocked()
	if success {
		b.setStateLocked(stateClosed)
		b.failures = 0
		return
	}
	b.failures++
	if b.failures >= b.threshold {
		b.setStateLocked(stateOpen)
		b.openedAt = b.clock.Now()
	}
}

func (b *Breaker) State() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.maybeHalfLocked()
	return b.state
}

// History returns recent state names from oldest to newest.
func (b *Breaker) History() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.maybeHalfLocked()
	n := len(b.history)
	if cap(b.scratch) < n {
		b.scratch = make([]string, n)
	} else {
		b.scratch = b.scratch[:n]
	}
	copy(b.scratch, b.history)
	return b.scratch
}
