// Package greet is one module of the workspace fixture; hello imports it through go.work.
package greet

// Hello greets name.
func Hello(name string) string {
	return "Hello, " + name
}
