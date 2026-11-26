package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode"

	"Advent-of-Code/Advent-of-Code-2025/go/helpers"
)

var SAMPLE = new([]byte(
	`11-22,
	95-115,
	998-1012,
	1188511880-1188511890,
	222220-222224,
	1698522-1698528,
	446443-446449,
	38593856-38593862,
	565653-565659,
	824824821-824824827,
	2121212118-2121212124`,
))

var REAL = new("../../puzzle_inputs/2025_day2_input.txt")

// Pass nil for the filePath to use SAMPLE
func fileWrapper(filePath *string) *[]byte {
	if filePath == nil {
		return SAMPLE
	} else {
		bytes, err := os.ReadFile(*filePath)
		if err != nil {
			panic(err)
		}
		return &bytes
	}
}

func formatInput(data *[]byte) []int {
	var ranges []int
	for v := range strings.SplitAfterSeq(string(*data), ",") {
		v = strings.TrimRight(strings.TrimLeftFunc(v, unicode.IsSpace), ",")
		for strNum := range strings.SplitSeq(v, "-") {
			strNum = strings.TrimRight(strNum, "\n")
			num, err := strconv.Atoi(strNum)
			if err != nil {
				panic(err)
			}
			ranges = append(ranges, num)
		}
	}
	return ranges
}

func main() {
	invalidIDsTotal := 0
	numbers := formatInput(fileWrapper(REAL))
	for i := 0; i < len(numbers); i += 2 {
		for num := range helpers.PyRange(numbers[i], numbers[i+1]+1) {
			strNum := strconv.Itoa(num)
			for i := range helpers.PyRange(1, len(strNum)) {
				if i == 1 && strings.Repeat(string(strNum[0]), len(strNum)) == strNum {
					invalidIDsTotal += num
					break
				}
				if strings.Repeat(strNum[:i], len(strNum)/i) == strNum {
					invalidIDsTotal += num
					break
				}
			}
		}
	}
	fmt.Println(invalidIDsTotal == 76169125915)
}
