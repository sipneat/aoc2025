package day5

import (
	"sort"
	"strconv"
	"strings"
)

type interval struct {
	start int
	end   int
}

func Part2() int {
	fresh_ranges, _ := read_day5()
	var intervals []interval
	ans := 0

	for _, fresh_range := range fresh_ranges {
		fresh_range := strings.Split(fresh_range, "-")
		start, _ := strconv.Atoi(fresh_range[0])
		end, _ := strconv.Atoi(fresh_range[1])
		intervals = append(intervals, interval{start, end})
	}

	sort.Slice(intervals, func(i int, j int) bool {
		return intervals[i].start < intervals[j].start
	})

	var merged_ranges []interval
	for _, inter := range intervals {
		n := len(merged_ranges)
		if n == 0 || inter.start > merged_ranges[n-1].end+1 {
			merged_ranges = append(merged_ranges, inter)
		} else {
			if inter.end > merged_ranges[n-1].end {
				merged_ranges[n-1].end = inter.end
			}
		}
	}

	for _, merged := range merged_ranges {
		ans += merged.end - merged.start + 1
	}
	return ans
}
