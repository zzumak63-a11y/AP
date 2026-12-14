package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println()
		fmt.Println("=== Assignment 1 ===")
		fmt.Println("1. Library 2. Shapes 3. Company 4. Bank 0. Exit")
		fmt.Print("> ")
		text, err := reader.ReadString('\n')
		choice := strings.TrimSpace(text)
	}
}
