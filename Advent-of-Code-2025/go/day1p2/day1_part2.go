package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"

	"Advent-of-Code/Advent-of-Code-2025/go/helpers"
)

var Input, _ = os.ReadFile("../../puzzle_inputs/2025_day1_input.txt")

func output(data *[]byte) int {
	startPos, counter, num := 50, 0, 0
	for v := range strings.SplitSeq(string(*data), "\n") {
		if v == "" {
			continue
		}
		num, _ = strconv.Atoi(v[1:])
		if v[0] == 'L' {
			num = -num
		}
		if num < 0 {
			rotations := num / -100
			remainder := num % -100
			counter += rotations
			if startPos != 0 && startPos+remainder <= 0 {
				counter++
			}
		} else {
			rotations := num / 100
			remainder := num % 100
			counter += rotations
			if startPos+remainder >= 100 {
				counter++
			}
		}
		startPos = helpers.Mod(startPos+num, 100)
	}
	return counter
}

func main() {
	fmt.Printf("Count %d", output(&Input))
}

func BenchmarkMain(b *testing.B) {
	for b.Loop() {
		output(&Input)
	}
}
