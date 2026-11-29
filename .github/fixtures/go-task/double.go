// Package task is a module for the Task Fixture call of go.yml: its Taskfile's ci task is the
// check, run with the Task of TASK_VERSION, since its go.mod declares no tool directive for Task.
package task

// Double doubles n.
func Double(n int) int {
	return 2 * n
}
