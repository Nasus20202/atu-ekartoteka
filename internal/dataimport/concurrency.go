package dataimport

import "sync"

// MapWithConcurrency runs mapper over items with at most concurrency workers
// and returns the results in input order. A concurrency below 1 runs one
// worker.
func MapWithConcurrency[T, R any](items []T, concurrency int, mapper func(item T, index int) R) []R {
	results := make([]R, len(items))
	if len(items) == 0 {
		return results
	}
	workers := min(max(concurrency, 1), len(items))

	next := make(chan int)
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for index := range next {
				results[index] = mapper(items[index], index)
			}
		})
	}
	for index := range items {
		next <- index
	}
	close(next)
	wg.Wait()
	return results
}
