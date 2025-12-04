package day1

import "strconv"

func Part2() int {
	inputs := read_day1()
	dial := 50
	var ans int

	for _, input := range inputs {
		direction := string(input[0])
		number, err := strconv.Atoi(input[1:])
		if err != nil {
			panic(err)
		}

		prev_dial := dial
		if direction == "R" {
			for step := 1; step <= number; step++ {
				if (prev_dial+step)%100 == 0 {
					ans += 1
				}
			}
			dial += number
		} else {
			for step := 1; step <= number; step++ {
				if (prev_dial-step)%100 == 0 {
					ans += 1
				}
			}
			dial -= number
		}
	}

	return ans
}
