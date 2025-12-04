package day4

import (
	"bufio"
	"os"
)

func read_day4() []string {
	var inputs []string

	f, err := os.Open("input/day4.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		inputs = append(inputs, scanner.Text())
	}

	return inputs
}
