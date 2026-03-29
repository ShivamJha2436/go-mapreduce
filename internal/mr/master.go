package mr

import (
    "io/ioutil"
    "sync"
)

// ExecuteMapTasks runs all map tasks concurrently
func ExecuteMapTasks(job *Job) []KeyValue {
    var wg sync.WaitGroup
    var mu sync.Mutex
    intermediate := []KeyValue{}

    for _, filename := range job.InputFiles {
        wg.Add(1)
        go func(f string) {
            defer wg.Done()
            // Read file content
            contentBytes, err := ioutil.ReadFile(f)
            if err != nil {
                panic(err)
            }
            content := string(contentBytes)

            // Call MapFunc with filename as key and content as value
            kvs := job.MapFunc(f, content)

            mu.Lock()
            intermediate = append(intermediate, kvs...)
            mu.Unlock()
        }(filename)
    }

    wg.Wait()
    return intermediate
}