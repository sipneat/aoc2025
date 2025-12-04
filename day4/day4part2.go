package day4

func Part2() int {
	inputs := read_day4()
	ans := 0
	move_made := false

	grid := make([][]rune, len(inputs))
	for i, line := range inputs {
		grid[i] = []rune(line)
	}

	for {
		for i := range grid {
			for j := range grid[i] {
				if !(grid[i][j] == '@') {
					continue
				}
				num_adjacent := 0
				directions := [][2]int{
					{-1, -1}, {-1, 0}, {-1, 1}, {0, -1}, {0, 1}, {1, -1}, {1, 0}, {1, 1},
				}
				for _, d := range directions {
					ni, nj := i+d[0], j+d[1]
					if ni >= 0 && ni < len(grid) && nj >= 0 && nj < len(grid[ni]) {
						neighbor := grid[ni][nj]
						if neighbor == '@' || neighbor == '-' {
							num_adjacent++
						}
					}
				}
				if num_adjacent < 4 {
					ans++
					grid[i][j] = '-'
					move_made = true
				}
			}
		}
		for i := range grid {
			for j := range grid[i] {
				if grid[i][j] == '-' {
					grid[i][j] = '.'
				}
			}
		}
		if !(move_made) {
			break
		}
		move_made = false
	}

	return ans
}
