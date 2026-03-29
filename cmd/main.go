package main

import (
	"fmt"
	"strings"

	"mapreduce-go/internal/mr"
)

// WordCountMap is the Map function for word count.
// It receives the input key (filename) and input value (file content),
// and returns a slice of KeyValue pairs (word, 1).
func WordCountMap(filename string, content string) []mr.KeyValue {
	words := strings.Fields(content)
	kvs := []mr.KeyValue{}
	for _, w := range words {
		kvs = append(kvs, mr.KeyValue{Key: w, Value: 1})
	}
	return kvs
}

// WordCountReduce is the Reduce function for word count.
// It receives a key (word) and all intermediate values (counts),
// sums them, and returns a single KeyValue pair (word, total count).
func WordCountReduce(key string, values []int) mr.KeyValue {
	sum := 0
	for _, v := range values {
		sum += v
	}
	return mr.KeyValue{Key: key, Value: sum}
}

func main() {
	// Define the MapReduce job
	job := mr.Job{
		InputFiles:       []string{"data/file1.txt", "data/file2.txt"},
		NumMapWorkers:    4,
		NumReduceWorkers: 4,
		MapFunc:          WordCountMap,
		ReduceFunc:       WordCountReduce,
	}

	// Execute Map phase
	intermediate := mr.ExecuteMapTasks(&job)

	// Shuffle intermediate data
	shuffled := mr.ShuffleIntermediateData(intermediate)

	// Execute Reduce phase
	results := mr.ExecuteReduceTasks(shuffled, job.ReduceFunc)

	// Print results to console
	fmt.Println("Word Count Results:")
	for _, kv := range results {
		fmt.Printf("%s: %d\n", kv.Key, kv.Value)
	}

	// Write results to output file
	err := mr.WriteResults("output/result.txt", results)
	if err != nil {
		fmt.Println("Error writing results:", err)
	} else {
		fmt.Println("Results written to output/result.txt")
	}
}