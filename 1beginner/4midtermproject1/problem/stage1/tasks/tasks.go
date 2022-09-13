package tasks

type TaskType int

type TaskStatus string

const (
	NewTaskID int = -1
)

type Epic struct {
	// todo
}

type Story struct {
	// todo
}

type Tasks struct {
	LastTaskID int           `json:"last_task_id"`
	Epics      map[int]Epic  `json:"epics"`
	Stories    map[int]Story `json:"stories"`
}
