package mr

import (
    "fmt"
    "os"
)

// WriteResults will write final KeyValue results to a file
func WriteResults(filename string, results []KeyValue) error {
    f, err := os.Create(filename)
    if err != nil {
        return err
    }
    defer f.Close()

    for _, kv := range results {
        _, err := fmt.Fprintf(f, "%s: %d\n", kv.Key, kv.Value)
        if err != nil {
            return err
        }
    }
    return nil
}