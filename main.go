package main

import (
	"fmt"

	"github.com/diegunio/welcome-golang/conditional"
	// "github.com/diegunio/welcome-golang/loop"
	// "github.com/diegunio/welcome-golang/print"
)

func main() {
	// print. because folder/package is named print in local directory
	// print.DescribePerson("Ola", 15, 152.4)

	// fmt.Printf("Outcome: %.2f\n", loop.Avg([]int{5, 2, 3, 4, 5}))

	grades := []int{21, 69, 100, 90, -10}
	for i, n := range grades {
		fmt.Printf("Grade no.%v : %v\n", i+1, conditional.Grade(n))
	}

	ages := []int{-2, 10, 18, 2137, 85}
	for _, n := range ages {
		fmt.Printf("Person is %v years old and it's %v\n", n, conditional.Old(n))
	}
}
