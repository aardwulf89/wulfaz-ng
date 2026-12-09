package sim

import (
	"sync"

	"wulfaz/internal/template"
)

// RunMany runs seeds cfg.Seed .. cfg.Seed+n-1 on up to workers goroutines,
// each with its own policy, and returns the logs in seed order.
func RunMany(c template.Content, cfg Config, n, workers int, newPolicy func() Policy) []RunLog {
	if workers < 1 {
		workers = 1
	}
	logs := make([]RunLog, n)
	next := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range next {
				run := cfg
				run.Seed = cfg.Seed + int64(i)
				logs[i] = Run(c, run, newPolicy())
			}
		}()
	}
	for i := 0; i < n; i++ {
		next <- i
	}
	close(next)
	wg.Wait()
	return logs
}
