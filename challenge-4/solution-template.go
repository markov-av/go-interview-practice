package main

import (
	"fmt"
	"sync"
)

// - queries: a list of starting nodes for BFS.
// - numWorkers: how many goroutines can process BFS queries simultaneously.
//
// Return a map from the query (starting node) to the BFS order as a slice of nodes.
// YOU MUST use concurrency (goroutines + channels) to pass the performance tests.
func ConcurrentBFSQueries(graph map[int][]int, queries []int, numWorkers int) map[int][]int {
	// TODO: Implement concurrency-based BFS for multiple queries.
	// Return an empty map so the code compiles but fails tests if unchanged.
	// A sample graph
	// 0 -> 1, 2
	// 1 -> 2, 3
	// 2 -> 3
	// 3 -> 4
	// 4 -> (none)
	// 5 -> 2

	var result sync.Map
	var wg sync.WaitGroup
	queriesCh := make(chan int, numWorkers)
	go func() {
		defer close(queriesCh)
		for _, head := range queries {
			queriesCh <- head
		}
	}()

	for range numWorkers {
		wg.Add(1)
		go func() {
			for head := range queriesCh {
				seen := make(map[int]struct{})
				queue := []int{head}
				seen[head] = struct{}{}
				path := make([]int, 0)

				for len(queue) > 0 {
					node := queue[0]
					queue = queue[1:]
					path = append(path, node)
					for _, next := range graph[node] {
						if _, ok := seen[next]; !ok {
							seen[next] = struct{}{}
							queue = append(queue, next)
						}
					}
				}
				result.Store(head, path)
			}
			wg.Done()
		}()
	}
	wg.Wait()
	res := make(map[int][]int)
	result.Range(func(k, v any) bool {
		key := k.(int)
		val := v.([]int)
		res[key] = val
		return true
	})
	return res
}

func main() {
	// You can insert optional local tests here if desired.
	graph := map[int][]int{
		0: {1, 2},
		1: {2, 3},
		2: {3},
		3: {4},
		4: {},
		5: {2},
	}

	result := ConcurrentBFSQueries(graph, []int{3, 4, 2, 5, 1}, 1)
	fmt.Printf("%v", result)
}
