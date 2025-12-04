package day2

import (
	"strconv"
	"strings"
)

func Part1() int {
	inputs := read_day2()
	ans := 0

	for _, input := range inputs {
		input := strings.Split(input, "-")
		start, _ := strconv.Atoi(input[0])
		end, _ := strconv.Atoi(input[1])

		for i := start; i <= end; i++ {
			i_str := strconv.Itoa(i)
			i_len := len(i_str)
			if !(i_len%2 == 0) {
				continue
			}
			l := 0
			r := i_len / 2
			for {
				if r == i_len {
					ans += i
					break
				}
				if !(i_str[l] == i_str[r]) {
					break
				}
				l++
				r++
			}
		}
	}

	return ans
}
