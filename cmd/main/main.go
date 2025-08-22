package main

import (
	"fmt"

	"github.com/radifan9/minitask-w8-d1-answer/internal/sliceutils"
)

func main() {
	fmt.Println("\n--- --- No 5 --- ---")

	// Test case: Insert 88 after the first occurrence of 66 in the slice
	originalSlice := []int{50, 75, 66, 20, 32, 90}
	target := 66
	newItem := 88

	modifiedSlice, err := sliceutils.InsertAfter([]int{50, 75, 66, 20, 32, 90}, 66, 88)
	if err != nil {
		fmt.Printf("Error: %s\n", err.Error())
	} else {
		fmt.Printf("Original slice: %v\n", originalSlice)
		fmt.Printf("After inserting %d after %d: %v\n", newItem, target, modifiedSlice)
	}

}
