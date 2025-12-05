package main

import (
	"aoc2025/day1"
	"aoc2025/day2"
	"aoc2025/day3"
	"aoc2025/day4"
	"aoc2025/day5"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "day1":
			fmt.Println("Day 1 Part 1 Answer: ", day1.Part1())
			fmt.Println("Day 1 Part 2 Answer: ", day1.Part2())
		case "day2":
			fmt.Println("Day 2 Part 1 Answer: ", day2.Part1())
			fmt.Println("Day 2 Part 2 Answer: ", day2.Part2())
		case "day3":
			fmt.Println("Day 3 Part 1 Answer: ", day3.Part1())
			fmt.Println("Day 3 Part 2 Answer: ", day3.Part2())
		case "day4":
			fmt.Println("Day 4 Part 1 Answer: ", day4.Part1())
			fmt.Println("Day 4 Part 2 Answer: ", day4.Part2())
		case "day5":
			fmt.Println("Day 5 Part 1 Answer: ", day5.Part1())
			fmt.Println("Day 5 Part 2 Answer: ", day5.Part2())
		default:
			fmt.Println("Unknown Day")
		}
	} else {
		fmt.Println("Please provide day")
	}
}
