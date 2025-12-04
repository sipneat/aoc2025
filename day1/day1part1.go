package day1

import (
	"strconv"
)

func Part1() int {
	inputs := read_day1()
	dial := 50
	var ans int

	for _, input := range inputs {
		direction := string(input[0])
		number, _ := strconv.Atoi(input[1:])

		if direction == "R" {
			dial += number
		} else {
			dial -= number
		}
		if dial%100 == 0 {
			ans += 1
		}
	}

	return ans
}
