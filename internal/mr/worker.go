package mr

import (
    "sync"
)

// ExecuteReduceTasks runs reduce tasks concurrently on shuffled data.
// Input: shuffled data and ReduceFunc
// Output: list of final KeyValue results
func ExecuteReduceTasks(shuffled map[string][]int, reduceFunc func(string, []int) KeyValue) []KeyValue {
    var wg sync.WaitGroup
    var mu sync.Mutex
    results := []KeyValue{}

    for key, values := range shuffled {
        wg.Add(1)
        go func(k string, v []int) {
            defer wg.Done()
            kv := reduceFunc(k, v)
            mu.Lock()
            results = append(results, kv)
            mu.Unlock()
        }(key, values)
    }

    wg.Wait()
    return results
}