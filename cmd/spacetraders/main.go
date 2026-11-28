package main

import (
	"fmt"
	"os"

	"github.com/Hanfried-Nguegan/spacetraders-go/internal/config"
)

func main() {
	fmt.Println("Galactic Mission Control")
	fmt.Println("SpaceTraders Fleet Management Platform")

	_, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
	fmt.Println("Configuration loaded successfully")
	fmt.Println("Initializing mission control...")
}
