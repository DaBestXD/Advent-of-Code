package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

var SAMPLE = []byte("11-22,95-115,998-1012,1188511880-1188511890,222220-222224,1698522-1698528,446443-446449,38593856-38593862,565653-565659,824824821-824824827,2121212118-2121212124")

var Input, _ = os.ReadFile("../../puzzle_inputs/2025_day2_input.txt")

func formatInput(data *[]byte) *[][]int {
	var ranges [][]int
	for v := range strings.SplitAfterSeq(string(*data), ",") {
		var numRange []int
		v = strings.TrimRight(v, ",")
		for v := range strings.SplitAfterSeq(v, "-") {
			v = strings.TrimRight(v, "-")
			num, _ := strconv.Atoi(v)
			numRange = append(numRange, num)
		}
		ranges = append(ranges, numRange)
	}
	return &ranges
}

func output(data *[][]int) int {
	sum := 0
	for _, v := range *data {
		for i := v[0]; i <= v[1]; i++ {
			strNum := strconv.Itoa(i)
			if len(strNum)%2 == 0 {
				midpoint := len(strNum) / 2
				if strNum[:midpoint] == strNum[midpoint:] {
					sum += i
				}
			}
		}
	}
	return sum
}

func main() {
	input := formatInput(&Input)
	fmt.Printf("Count %d\n", output(input))
}

func BenchmarkMain(b *testing.B) {
	input := formatInput(&Input)
	for b.Loop() {
		output(input)
	}
}
