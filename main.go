package main

import "fmt"

func describePerson(name string, age int, height float64) string {
	heightMeters := height / 100
	return fmt.Sprintf("Imie: %v, Wiek: %v, Wzrost: %.2f m", name, age, heightMeters)
}

func main() {

	fmt.Println(describePerson("Ola", 15, 152.4))
}
