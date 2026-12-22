package main

import (
	"fmt"
	"sync"
	"time"
)

type bucket struct {
	sync.Mutex
	second int64
	count  int
}

type taxCollector struct {
	buckets []bucket
}

func Constructor(size int) *taxCollector {
	if size <= 0 {
		panic("window must be positive")
	}
	return &taxCollector{buckets: make([]bucket, size)}
}

func collectTax(obj *taxCollector) {
	obj.collectAt(time.Now().Unix())
}

func (obj *taxCollector) collectAt(second int64) {
	b := &obj.buckets[second%int64(len(obj.buckets))]
	b.Lock()
	defer b.Unlock()
	// A delayed writer must not clear a newer turn of the ring.
	if b.second > second {
		return
	}
	if b.second != second {
		b.second = second
		b.count = 0
	}
	b.count++
}

func totalTax(obj *taxCollector) int {
	return obj.totalAt(time.Now().Unix())
}

func (obj *taxCollector) totalAt(second int64) int {
	total := 0
	for i := range obj.buckets {
		b := &obj.buckets[i]
		b.Lock()
		age := second - b.second
		if age >= 0 && age < int64(len(obj.buckets)) {
			total += b.count
		}
		b.Unlock()
	}
	return total
}

func main() {
	treasury := Constructor(60)
	var wg sync.WaitGroup
	for i := 0; i < 10000000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			collectTax(treasury)
		}()
	}
	wg.Wait()
	fmt.Println("Total Tax: ", totalTax(treasury))
	fmt.Println("All taxes collected safely.")
}
