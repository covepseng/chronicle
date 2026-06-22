package worker

import "sync"

// Pool manages a concurrent set of workers.
type Pool struct {
	workers int
	wg      sync.WaitGroup
}

func NewPool(workers int) *Pool {
	return &Pool{workers: workers}
}

// Run starts the workers consuming from the jobs channel.
func (p *Pool) Run(jobs <-chan string, processor func(string)) {
	for i := 0; i < p.workers; i++ {
		p.wg.Add(1)
		go func() {
			defer p.wg.Done()
			for job := range jobs {
				processor(job)
			}
		}()
	}
	p.wg.Wait()
}
