package day2

import (
	"strconv"
	"strings"
)

func Part2() int {
	inputs := read_day2()
	ans := 0

	for _, input := range inputs {
		input := strings.Split(input, "-")
		start, _ := strconv.Atoi(input[0])
		end, _ := strconv.Atoi(input[1])

		for i := start; i <= end; i++ {
			i_str := strconv.Itoa(i)
			i_len := len(i_str)
			max_step := i_len / 2

			for step := 1; step <= max_step; step++ {
				if !(i_len%step == 0) {
					continue
				}
				l := 0
				r := step
				window := i_str[l:r]
				invalid_flag := false

				for {
					if r > i_len {
						ans += i
						invalid_flag = true
						break
					}
					if !(i_str[l:r] == window) {
						break
					}
					l += step
					r += step
				}
				if invalid_flag {
					break
				}
			}
		}
	}

	return ans
}
