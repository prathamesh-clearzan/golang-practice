package main

import "fmt"

func add(a, b int) int {
	return a + b
}

func multiply(a, b int) int {
	return a * b
}

func swap(x, y string) (string, string) {
	return y, x
}

func sumAll(nums ...int) int {
	total := 0
	for _, v := range nums {
		total += v
	}
	return total
}

func applyOp(a, b int, op func(int, int) int) int {
	return op(a, b)
}

func main() {
	fmt.Println("Add:", add(10, 20))
	fmt.Println("Multiply:", multiply(3, 4))

	a, b := swap("hello", "world")
	fmt.Println("Swapped:", a, b)

	fmt.Println("SumAll:", sumAll(1, 2, 3, 4, 5))

	result := applyOp(5, 3, multiply)
	fmt.Println("applyOp multiply:", result)
}
