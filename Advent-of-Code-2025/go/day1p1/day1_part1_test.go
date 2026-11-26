package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

var input, _ = os.ReadFile("../../puzzle_inputs/2025_day1_input.txt")

func output(data *[]byte) int {
	startPos, counter, num := 50, 0, 0
	for v := range strings.SplitSeq(string(*data), "\n") {
		if v == "" {
			continue
		}
		num, _ = strconv.Atoi(v[1:])
		if v[0] == 'L' {
			num *= -1
		}
		startPos += num
		startPos %= 100
		if startPos == 0 {
			counter++
		}
	}
	return counter
}

func main() {
	fmt.Printf("Count %d", output(&input))
}

func BenchmarkMain(b *testing.B) {
	for b.Loop() {
		output(&input)
	}
}
