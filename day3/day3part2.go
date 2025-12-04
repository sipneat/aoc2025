package day3

import (
	"strconv"
)

type Pair struct {
	Index int
	Value int
}

func Part2() int {
	inputs := read_day3()
	ans := 0

	for _, input := range inputs {
		k := 12
		input_len := len(input)
		result := make([]byte, 0, k)

		for i := range input_len {
			for len(result) > 0 && len(result)+input_len-i > k && result[len(result)-1] < input[i] {
				result = result[:len(result)-1]
			}
			if len(result) < k {
				result = append(result, input[i])
			}
		}

		combined_int, _ := strconv.Atoi(string(result))
		ans += combined_int
	}

	return ans
}
