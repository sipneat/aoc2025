package day5

import (
	"bufio"
	"os"
)

func read_day5() ([]string, []string) {
	var fresh_ranges []string
	var ids []string

	f, err := os.Open("input/day5.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	blank := false
	for scanner.Scan() {
		if scanner.Text() == "" {
			blank = true
			continue
		}
		if !blank {
			fresh_ranges = append(fresh_ranges, scanner.Text())
		} else {
			ids = append(ids, scanner.Text())
		}
	}

	return fresh_ranges, ids
}
