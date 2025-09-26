package main

import "fmt"

func main() {
	a, b := 12, 5

	fmt.Println("Addition:", a+b)
	fmt.Println("Subtraction:", a-b)
	fmt.Println("Multiplication:", a*b)
	fmt.Println("Division:", a/b)
	fmt.Println("Modulo:", a%b)

	c := 10
	c += 5
	fmt.Println("c after += 5:", c)
	c *= 2
	fmt.Println("c after *= 2:", c)

	x, y := true, false
	fmt.Println("AND:", x && y)
	fmt.Println("OR:", x || y)
	fmt.Println("NOT:", !x)

	arr := [5]int{1, 2, 3, 4, 5}
	fmt.Println("Array:", arr)

	slice := []string{"go", "java", "python"}
	slice = append(slice, "rust")
	fmt.Println("Slice:", slice)

	m := map[string]int{"a": 1, "b": 2}
	m["c"] = 3
	fmt.Println("Map:", m)
}
