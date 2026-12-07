package fizzbuzz

import "fmt"

func FizzBuzz(arr []int) {
	for _, v := range arr {
		switch true {
		case v%3 == 0:
			fmt.Println(v, "is Fizz")
		case v%5 == 0:
			fmt.Println(v, "is Buzz")
		default:
			fmt.Println(v, "is Fizz Buzz")
		}
	}
}
