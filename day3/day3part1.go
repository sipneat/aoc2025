package day3

import (
	"strconv"
)

func Part1() int {
	inputs := read_day3()
	ans := 0
	for _, input := range inputs {
		max_l := int(input[0] - '0')
		max_r := 0
		r := 1
		for {
			if r > len(input)-1 {
				break
			}
			digit_r := int(input[r] - '0')
			if digit_r > max_l && !(r == len(input)-1) {
				max_l = digit_r
				max_r = 0
			} else if digit_r > max_r {
				max_r = digit_r
			}
			r++
		}
		combined_str := strconv.Itoa(max_l) + strconv.Itoa(max_r)
		combined_int, _ := strconv.Atoi(combined_str)
		ans += combined_int
	}

	return ans
}
