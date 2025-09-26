package main

import "fmt"

func main() {
	n := 15
	if n%2 == 0 {
		fmt.Println("Even")
	} else {
		fmt.Println("Odd")
	}

	for i := 1; i <= 5; i++ {
		fmt.Println("For loop:", i)
	}

	j := 0
	for j < 3 {
		fmt.Println("While style loop:", j)
		j++
	}

	switch n {
	case 10:
		fmt.Println("Ten")
	case 15:
		fmt.Println("Fifteen")
	default:
		fmt.Println("Other")
	}

	nums := []int{1, 2, 3, 4, 5}
	for idx, val := range nums {
		fmt.Println("Index:", idx, "Value:", val)
	}
}
