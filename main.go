package main

import (
	"fmt"
	"os"

	"github.com/botondmester/goignore"
)

func usage(programName string) {
	fmt.Println("Usage: " + programName + " <single pathname>")
}

func main() {
	if len(os.Args) < 2 {
		usage(os.Args[0])
		os.Exit(0)
	}

	ignoreObject, err := goignore.CompileIgnoreFile(".gitignore")
	if err != nil {
		fmt.Println("No .gitignore found!")
		os.Exit(0)
	}

	path := os.Args[1]

	if ignoreObject.MatchesPath(path) {
		fmt.Println(path)
		os.Exit(0)
	}

	os.Exit(1)
}
