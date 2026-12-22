package main

import (
	"context"
	"sync"
	"time"
)

// clockCtx vence pelo relógio, conferido dentro de Done: no WASM (wasip1)
// o Go roda numa thread só e o timer do context.WithTimeout não dispara
// enquanto o filtro não devolve o controle. O gojq chama Done a cada
// instrução; o relógio é lido a cada checkEvery chamadas.
type clockCtx struct {
	context.Context
	end  time.Time
	n    int
	once sync.Once
	ch   chan struct{}
}

const checkEvery = 1024

func withClock(parent context.Context, d time.Duration) *clockCtx {
	return &clockCtx{Context: parent, end: time.Now().Add(d), ch: make(chan struct{})}
}

func (c *clockCtx) Deadline() (time.Time, bool) { return c.end, true }

func (c *clockCtx) Done() <-chan struct{} {
	if c.n++; c.n%checkEvery == 0 && time.Now().After(c.end) {
		c.once.Do(func() { close(c.ch) })
	}
	return c.ch
}

func (c *clockCtx) Err() error {
	select {
	case <-c.ch:
		return context.DeadlineExceeded
	default:
	}
	if time.Now().After(c.end) {
		c.once.Do(func() { close(c.ch) })
		return context.DeadlineExceeded
	}
	return c.Context.Err()
}
