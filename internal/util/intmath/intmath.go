package intmath

type Integer interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64
}

func Abs[I Integer](x I) I {
	if x < 0 {
		return -x
	}
	return x
}

func CeilDivide[I Integer](x, y I) I {
	// Taken from Rust's div_ceil
	q, r := x/y, x%y
	if r > 0 {
		return q + 1
	}
	return q
}
