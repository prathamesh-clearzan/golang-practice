package main

import "fmt"

type Student struct {
	Name  string
	Age   int
	Grade string
}

func (s Student) display() {
	fmt.Println("Name:", s.Name, "Age:", s.Age, "Grade:", s.Grade)
}

func (s *Student) updateGrade(newGrade string) {
	s.Grade = newGrade
}

func main() {
	s := Student{"Tejs", 21, "A"}
	s.display()
	s.updateGrade("B")
	s.display()

	students := []Student{
		{"A", 20, "A"},
		{"B", 22, "B"},
	}
	for _, st := range students {
		st.display()
	}
}
