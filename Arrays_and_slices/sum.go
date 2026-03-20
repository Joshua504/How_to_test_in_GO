package main

func Sum(num []int) int {
	sum := 0
	for _, number := range num {
		sum += number
	}
	return sum
}

func SumAll(numToSum ...[]int) []int {
	// lenOfNum := len(numToSum)
	// sum := make([]int, lenOfNum)

	// for i, num := range numToSum {
	// 	sum[i] = Sum(num)
	// }
	var sum []int

	for _, num := range numToSum {
		sum = append(sum, Sum(num))
	}
	return sum
}

func SumAllTails(numToSum ...[]int) []int {

	var sum []int

	for _, num := range numToSum {
		if len(num) == 0 {
			sum = append(sum, 0)
		} else {
			tail := num[1:]
			sum = append(sum, Sum(tail))
		}
	}
	return sum
}
