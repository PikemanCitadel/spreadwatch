package util

import "math"

func Round(val float64, precision int) float64 {
	ratio := math.Pow(10, float64(precision))
	return math.Round(val*ratio) / ratio
}

func PercentDiff(a, b float64) float64 {
	if a == 0 {
		return 0
	}
	return ((b - a) / a) * 100
}

func Abs(a float64) float64 {
	if a < 0 {
		return -a
	}
	return a
}

func Min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
