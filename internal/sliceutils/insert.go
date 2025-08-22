package sliceutils

import (
	"errors"
)

// InsertAfter inserts a new element immediately after the first occurance of a target element.
// T : standard Go convention for generic type parameter
func InsertAfter[T string | bool | int](items []T, target, newItem T) ([]T, error) {

	// Find the index of the target element
	targetIndex := -1
	for i, v := range items {
		if target == v {
			targetIndex = i
			break
		}
	}

	// Return error if target element is not found
	if targetIndex == -1 {
		// errors.New() is a function from the errors package that creates a new error with a given text message. It's the most basic and commonly used way to create errors in Go.
		return nil, errors.New("target element not found")
	}

	// Split the slice into two parts
	firstPart := items[:targetIndex+1]
	secondPart := items[targetIndex+1:]

	results := make([]T, targetIndex+1)
	copy(results, firstPart)

	results = append(results, newItem)
	results = append(results, secondPart...)

	return results, nil
}
