package main

import (
	"fmt"
	"os"
)

const version = "0.0.0-m0"

func main() {
	fmt.Printf("axiom %s\n", version)
	os.Exit(0)
}
