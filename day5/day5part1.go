package day5

import (
	"strconv"
	"strings"
)

func Part1() int {
	fresh_ranges, ids := read_day5()
	ans := 0

	for _, id := range ids {
		num, _ := strconv.Atoi(id)
		for _, fresh_range := range fresh_ranges {
			fresh_range := strings.Split(fresh_range, "-")
			start, _ := strconv.Atoi(fresh_range[0])
			end, _ := strconv.Atoi(fresh_range[1])
			if num <= end && num >= start {
				ans++
				break
			}
		}
	}

	return ans
}
