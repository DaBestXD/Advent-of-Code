// Package helpers aoc math helpers etc.
package helpers

import "iter"

type Integer interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
}

type Float interface {
	~float32 | ~float64
}

type Number interface {
	Integer | Float
}

// Mod from: https://www.reddit.com/r/golang/comments/bnvik4/comment/enaw5ag/
// Only change is from dividend = dividend % modulus to dividend %= modulus
// Returns wrapped values for negative dividends
// Example: -20 % 100 = 80
func Mod[T Integer](dividend T, modulus T) T {
	if modulus < 0 {
		modulus = -modulus
	}
	dividend %= modulus
	if dividend < 0 {
		return dividend + modulus
	}
	return dividend
}

// PyRange must be provide at least one int value
// Step must be positive
//
// Example: PyRange(10)
// Will provide an iterator that starts from 0 upwards until 9
//
// Example: PyRange(2, 10)
// Will provide an interator that starts from 2 upwards until 9
//
// Example: PyRange(2, 10, 2)
// Will provide an interator that starts from 2 upwards until 9
// with steps of 2
func PyRange(nums ...int) iter.Seq[int] {
	numLen := len(nums)
	if numLen > 3 || numLen == 0 {
		panic("can only use at most 3 values(start, stop, step)")
	}
	step, start, stop := 1, 0, nums[0]
	if numLen >= 2 {
		start = nums[0]
		stop = nums[1]
	}
	if numLen == 3 {
		step = nums[2]
		if step < 1 {
			panic("step cannot be negative or 0")
		}
	}
	return func(yield func(int) bool) {
		for i := start; i < stop; i += step {
			if !yield(i) {
				return
			}
		}
	}
}
