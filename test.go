package main

import "fmt"

func main() {
	nums := 5000
	result := selfNumber(nums)
	fmt.Println(result)
}

func selfNumber(nums int) int {
	hasil := 0
	for i := 0; i < nums; i++ {
		for j := 0; j < nums; j++ {
			if i+j == i {
				continue
			} else {
				hasil += i
			}
		}
	}
	return hasil
}
