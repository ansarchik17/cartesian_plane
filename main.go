package main

import "fmt"

func main() {
	result1 := SuMin(6)
	result2 := SuMax(6)
	result3 := SumSum(6)
	fmt.Println(result1)
	fmt.Println(result2)
	fmt.Println(result3)
}
func SuMin(m int) int64 {
	return int64((m * (m + 1) * (2*m + 1)) / 6)
}
func SuMax(m int) int64 {
	return SumSum(m) - SuMin(m)
}
func SumSum(m int) int64 {
	return int64(m * m * (m + 1))
}
