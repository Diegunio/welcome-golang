package print

import "fmt"

func DescribePerson(name string, age int, height float64) {
	heightMeters := height / 100
	fmt.Printf("Imie: %v, Wiek: %v, Wzrost: %.2f m", name, age, heightMeters)
}
