package day2

import (
	"bufio"
	"os"
	"strings"
)

func read_day2() []string {
	var inputs []string

	f, err := os.Open("input/day2.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	var raw_inputs string
	if scanner.Scan() {
		raw_inputs = scanner.Text()
	}
	inputs = strings.Split(raw_inputs, ",")

	return inputs
}
