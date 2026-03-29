package mr

// ShuffleIntermediateData groups KeyValue pairs by their keys.
// Input: list of KeyValue pairs from map tasks
// Output: map of key -> list of values
func ShuffleIntermediateData(intermediate []KeyValue) map[string][]int {
    shuffled := make(map[string][]int)

    for _, kv := range intermediate {
        // Append the value to the slice of the corresponding key
        shuffled[kv.Key] = append(shuffled[kv.Key], kv.Value)
    }

    return shuffled
}