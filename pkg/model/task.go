package model

type TaskState string

const (
	Queued  TaskState = "queued"
	Running TaskState = "running"
	Done    TaskState = "done"
	Failed  TaskState = "failed"
)

type Task struct {
	ID         string `json:"id"`
	State      TaskState
	Retries    int64
	Payload    string `json:"payload"`
	MaxRetries int64  `json:"max_retries"`
}
