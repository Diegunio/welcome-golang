package loop

func Sum(numbers []int) int {
	sum := 0
	for _, n := range numbers {
		sum += n
	}
	return sum
}

func Count(numbers []int) int {
	i := 0
	for range numbers {
		i++
	}
	return i
}

func Avg(numbers []int) float64 {
	return float64(Sum(numbers)) / float64(Count(numbers))
}
