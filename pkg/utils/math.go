package utils

import (
	"math/rand"
	"strconv"

	"github.com/shopspring/decimal"
)

// Int64RandMinMax rand
func Int64RandMinMax(min, max int64) int64 {
	if max-min <= 0 {
		return min
	}
	return rand.Int63()%(max-min+1) + min
}

// Compare comp
type Compare interface {
	int64 | int32 | int | int16 | int8 | uint64 | uint32 | uint | uint16 | uint8
}

type Compare2 interface {
	int64 | int32 | int | int16 | int8
}

// Min min
func Min[T Compare](a, b T) T {
	if a > b {
		return b
	}
	return a
}

// Max max
func Max[T Compare](a, b T) T {
	if a > b {
		return a
	}
	return b
}

// Abs abs
func Abs[T Compare2](a T) T {
	if a > 0 {
		return a
	}
	return a * (T)(-1)
}

func Int64Max(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

func Int64Abs(a int64) int64 {
	if a > 0 {
		return a
	}
	return a * -1
}

func MinInt(a, b int) int {
	if a > b {
		return b
	} else {
		return a
	}
}

func MinUInt(a, b uint) uint {
	if a > b {
		return b
	} else {
		return a
	}
}

func MinF(a, b float64) float64 {
	if a > b {
		return b
	} else {
		return a
	}
}

func MinF32(a, b float32) float32 {
	if a > b {
		return b
	} else {
		return a
	}
}

func MaxInt32(a, b int32) int32 {
	if a > b {
		return a
	} else {
		return b
	}
}

func MinInt32(a, b int32) int32 {
	if a < b {
		return a
	} else {
		return b
	}
}

func MaxInt(a, b int) int {
	if a > b {
		return a
	} else {
		return b
	}
}

func MaxUInt(a, b uint) uint {
	if a > b {
		return a
	} else {
		return b
	}
}

func MaxF(a, b float64) float64 {
	if a < b {
		return b
	} else {
		return a
	}
}

func MaxF32(a, b float32) float32 {
	if a < b {
		return b
	} else {
		return a
	}
}

// StrCompare 字符串的比较
func StrCompare(a, b string) bool {
	aa, _ := strconv.ParseInt(a, 10, 64)
	bb, _ := strconv.ParseInt(b, 10, 64)
	return aa < bb
}

// MinDecimal 返回两个 decimal.Decimal 中的较小值
func MinDecimal(a, b decimal.Decimal) decimal.Decimal {
	if a.LessThan(b) {
		return a
	}
	return b
}

// MaxDecimal 返回两个 decimal.Decimal 中的较大值
func MaxDecimal(a, b decimal.Decimal) decimal.Decimal {
	if a.GreaterThan(b) {
		return a
	}
	return b
}
