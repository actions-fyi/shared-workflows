// Package fixture is a module for the Go Fixture call of go.yml: it is vetted, built and tested.
package fixture

// Sum adds its arguments.
func Sum(values ...int) int {
	total := 0
	for _, value := range values {
		total += value
	}
	return total
}
