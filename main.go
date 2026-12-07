package main

import (
	fizzbuzz "algorithm/FizzBuzz"
	binarysearch "algorithm/binarySearch"
	"algorithm/linearsearch"
	"fmt"
)

func main() {
	data1 := []int{1, 5, 6, 3, 7, 8, 12, 56, 74, 34, 12, 5, 9, 8, 59}
	data2 := []int{1, 3, 5, 7, 9, 11, 13, 15, 17, 19, 21, 23, 25, 27, 29, 31, 33, 35, 37, 39, 41, 43, 45, 47, 49, 51, 53, 55, 57, 59}
	dataFizzBuzz := []int{3, 5, 9, 25, 40, 10, 18, 19, 30, 15}

	index, resultLinear := linearsearch.LinearSearch(data1, 35)
	resultBinary := binarysearch.BinarySearch(data2, 59)

	fmt.Println(index, resultLinear)
	fmt.Println(resultBinary)
	fizzbuzz.FizzBuzz(dataFizzBuzz)
}
