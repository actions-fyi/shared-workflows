// Package hello is the other module of the workspace fixture. It requires example.com/greet,
// which no proxy serves: go.work resolves it to ../greet, and so does the replace directive in
// go.mod, without which go mod tidy and go mod verify can't resolve it.
package hello

import "example.com/greet"

// World greets the world.
func World() string {
	return greet.Hello("World")
}
