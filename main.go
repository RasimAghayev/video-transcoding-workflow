package main

import "fmt"

// greeting returns the start-up message printed by the service.
func greeting() string {
	return "Hello from Go"
}

func main() {
	fmt.Println(greeting())
}
