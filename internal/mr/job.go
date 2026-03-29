package mr

// KeyValue is the intermediate key-value pair.
type KeyValue struct {
	Key  string
	Value int
}

// Job represents a MapReduce job.
type Job struct {
	InputFiles []string
	NumMapWorkers	int
	NumReduceWorkers int
	MapFunc    func(string, string) []KeyValue
	ReduceFunc func(key string, values []int) KeyValue

}