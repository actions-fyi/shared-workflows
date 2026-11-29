// Package one is one of two independent modules of the go-modules fixture, each checked by a job of its own.
package one

// Name returns the module's name.
func Name() string {
	return "one"
}
