package main

import (
	"sync"
	"testing"
)

func TestWindowRollover(t *testing.T) {
	c := Constructor(3)
	c.collectAt(10)
	c.collectAt(11)
	if got := c.totalAt(13); got != 1 {
		t.Fatalf("expired bucket still counted: %d", got)
	}
	c.collectAt(13)
	c.collectAt(10)
	if got := c.totalAt(13); got != 2 {
		t.Fatalf("late write changed total: %d", got)
	}
	if got := c.totalAt(16); got != 0 {
		t.Fatalf("idle window has %d coins", got)
	}
}

func TestConcurrentCollection(t *testing.T) {
	c := Constructor(3)
	var wg sync.WaitGroup
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); c.collectAt(10) }()
	}
	wg.Wait()
	if got := c.totalAt(10); got != 1000 {
		t.Fatalf("got %d coins", got)
	}
}
