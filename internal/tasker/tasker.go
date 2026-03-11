package tasker

import "github.com/ranxx/go-server-template/pkg/task"

var (
	tasker = task.Init[int64](task.NewIntIncr(int64(0)))
)

// Get get tasker
func Get() *task.Tasker[int64, *task.IntIncr[int64]] {
	return tasker
}

// Init init
func Init() {
	tasker.Start()
}

// Stop stop
func Stop() {
	tasker.Stop()
}
