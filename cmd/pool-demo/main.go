package main

import (
	"fmt"
	"sync"
	"time"
)

type job struct {
	ID  int
	URL string
}

type result struct {
	JobID   int
	Summary string
}

func main() {
	const numJobs = 10
	const numWorkers = 3

	jobs := make(chan job, numJobs)
	results := make(chan result, numJobs)

	var wg sync.WaitGroup

	for w := 1; w <= numWorkers; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done() //工人返回时，计数减1
			for j := range jobs {
				time.Sleep(300 * time.Millisecond) //模拟网络耗时
				results <- result{
					JobID:   j.ID,
					Summary: fmt.Sprintf("工人%d 完成 %s", workerID, j.URL),
				}
			}
		}(w)
	}

	for i := 1; i <= numJobs; i++ {
		jobs <- job{
			ID:  i,
			URL: fmt.Sprintf("https://friend%d.example.com/feed", i)}
	}

	close(jobs)

	wg.Wait()
	close(results)

	for r := range results {
		fmt.Println(r.JobID, r.Summary)
	}
}
