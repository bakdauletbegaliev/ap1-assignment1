package main

import (
	"fmt"
	"strconv"
)

func NewRoom(rows, cols int) [][]bool {
	room := make([][]bool, rows)

	for i := range room {
		room[i] = make([]bool, cols)
	}

	return room
}

func Reserve(room [][]bool, seat string) error {
	if len(seat) < 2 || seat[0] < 'A' || seat[0] > 'Z' {
		return fmt.Errorf("invalid seat %q", seat)
	}

	number, err := strconv.Atoi(seat[1:])
	if err != nil || seat[1] < '0' || seat[1] > '9' {
		return fmt.Errorf("invalid seat %q", seat)
	}

	row := int(seat[0] - 'A')
	col := number - 1

	if row >= len(room) || col < 0 || col >= len(room[row]) {
		return fmt.Errorf("seat %s does not exist", seat)
	}

	if room[row][col] {
		return fmt.Errorf("seat %s is already taken", seat)
	}

	room[row][col] = true
	return nil
}

func FindBlock(room [][]bool, k int) (string, bool) {
	if k <= 0 {
		return "", false
	}

	for i, row := range room {
		free := 0

		for j, taken := range row {
			if taken {
				free = 0
			} else {
				free++
			}

			if free == k {
				start := j - k + 2
				return fmt.Sprintf("%c%d", 'A'+i, start), true
			}
		}
	}

	return "", false
}

func ReserveBlock(room [][]bool, k int) ([]string, error) {
	first, found := FindBlock(room, k)

	if !found {
		return nil, fmt.Errorf("no block of %d free seats", k)
	}

	row := int(first[0] - 'A')
	number, _ := strconv.Atoi(first[1:])

	var seats []string

	for i := 0; i < k; i++ {
		room[row][number+i-1] = true
		seats = append(seats, fmt.Sprintf("%c%d", first[0], number+i))
	}

	return seats, nil
}

func Render(room [][]bool) string {
	if len(room) == 0 {
		return ""
	}

	result := " "

	for i := range room[0] {
		result += " " + strconv.Itoa(i+1)
	}

	for i, row := range room {
		result += "\n" + string(rune('A'+i))

		for _, taken := range row {
			if taken {
				result += " X"
			} else {
				result += " ."
			}
		}
	}

	return result
}

func Occupancy(room [][]bool) float64 {
	total, occupied := 0, 0

	for _, row := range room {
		for _, taken := range row {
			total++

			if taken {
				occupied++
			}
		}
	}

	if total == 0 {
		return 0
	}

	return float64(occupied) / float64(total) * 100
}

func main() {
	room := NewRoom(4, 8)

	seats := []string{
		"A3", "A4", "B1", "B2", "B3", "B7", "C5", "D2",
		"Z1", "A9", "A3", "B",
	}

	for _, seat := range seats {
		err := Reserve(room, seat)

		if err != nil {
			fmt.Println("error:", err)
		}
	}

	for _, k := range []int{3, 6, 7} {
		block, err := ReserveBlock(room, k)

		if err != nil {
			fmt.Println("block error:", err)
		} else {
			fmt.Printf("block of %d: %v\n", k, block)
		}
	}

	fmt.Println(Render(room))
	fmt.Printf("occupancy: %.1f%%\n", Occupancy(room))
}
