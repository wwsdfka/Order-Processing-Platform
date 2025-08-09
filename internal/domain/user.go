package main

import (
	"fmt"
	"os"
)

func main() {

	file, err := os.Open("./content.txt")
	fmt.Println("file :", file)
	fmt.Println("error:", err)
}
