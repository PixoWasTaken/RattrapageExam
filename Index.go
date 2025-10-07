package piscine

import "fmt"

func Index(index []int, n int) int {

	sum := 0

	for range index {

		if index == n {
			sum += 1
		} else {

			sum = -1
		}
	}
	fmt.Println("sum")
}
