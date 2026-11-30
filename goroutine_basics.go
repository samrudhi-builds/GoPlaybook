package main

import (
	"fmt"
	"sync"
	"time"
)

func task(name string) {
	fmt.Printf("%s starting...\n", name)
	time.Sleep(time.Second)
	fmt.Printf("%s completed!\n", name)
}

func sequentialTasks(names []string) {
	fmt.Println("\n=== Sequential Execution ===")
	start := time.Now()

	for _, name := range names {
		task(name)
	}

	fmt.Printf("Sequential took: %v\n", time.Since(start))
}

func concurrentTasks(names []string) {
	fmt.Println("\n=== Concurrent Execution ===")
	start := time.Now()

	var group sync.WaitGroup
	for _, name := range names {
		group.Add(1)
		go func(name string) {
			defer group.Done()
			task(name)
		}(name)
	}
	group.Wait()

	fmt.Printf("Concurrent took: %v\n", time.Since(start))
}

func main() {
	fmt.Println("GOROUTINES DEMO: Sequential vs Concurrent")
	names := []string{"Task 1", "Task 2", "Task 3"}
	sequentialTasks(names)
	concurrentTasks(names)

	fmt.Println("\nGoroutines let these tasks overlap. The WaitGroup waits for them to finish.")
}
