package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/wakysuuui/AP1-ArsenZeinabil/bank"
	"github.com/wakysuuui/AP1-ArsenZeinabil/company"
	"github.com/wakysuuui/AP1-ArsenZeinabil/library"
	"github.com/wakysuuui/AP1-ArsenZeinabil/shapes"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n=== Assignment 1: Go Basics ===")
		fmt.Println("1. Library")
		fmt.Println("2. Shapes")
		fmt.Println("3. Company")
		fmt.Println("4. Bank")
		fmt.Println("0. Exit")
		fmt.Print("Choose an exercise: ")

		choice, _ := reader.ReadString('\n')
		switch strings.TrimSpace(choice) {
		case "1":
			library.Run()
		case "2":
			shapes.Run()
		case "3":
			company.Run()
		case "4":
			bank.Run()
		case "0":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid choice. Please choose 0-4.")
		}
	}
}
