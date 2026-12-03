package main

import (
	"fmt"
	"cs2goph/cssorce"
)

func main() {
	content, err := cssorce.LoadHello()
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Reading data:", content)
}
