package util

import (
	"strings"

	"github.com/klarlanguage/klar/internal/util/intmath"
)

// Based on https://github.com/gleam-lang/gleam/tree/main/compiler-core/src/error.rs
func DidYouMean(provided string, options []string) string {
	if len(options) == 0 {
		return "" // No options
	}
	if len(options) == 1 {
		return options[0] // Only 1 correct option
	}
	// Case-insensitive match
	for _, option := range options {
		if strings.EqualFold(provided, option) {
			return option
		}
	}

	providedRunes := []rune(provided)
	threshold := max(len(providedRunes)/3, 1)
	type item struct {
		option string
		dist   int
	}
	items := make([]item, len(options))
	for i, opt := range options {
		items[i] = item{
			option: opt,
			dist:   editDistanceWithSubstrings([]rune(opt), providedRunes, threshold),
		}
	}

	best := Min(items, func(i item) int { return i.dist })
	if best.dist > 0 {
		return best.option
	}
	return "" // All options exceed the edit distance threshold
}

func editDistanceWithSubstrings(a, b []rune, limit int) int {
	lenA, lenB := len(a), len(b)
	// There is a large length difference if the length of one is less than half of the other's
	isLargeLenDiff := lenA*2 < lenB || lenB*2 < lenA
	lenDiff := intmath.Abs(lenA - lenB)
	dist := EditDistance(a, b, limit)

	score := dist - lenDiff
	switch {
	case isLargeLenDiff:
		// If there's a large length difference, add it to the score
		score += lenDiff
	case score == 0 && lenDiff > 0:
		score = 1
	default:
		score += intmath.CeilDivide(lenDiff, 2)
	}

	if score > limit {
		return 0
	}
	return score
}

func EditDistance(a, b []rune, limit int) int {
	// Ensure a is the longer string
	if len(a) < len(b) {
		a, b = b, a
	}
	minDist := len(a) - len(b)
	// Return early if we know the limit will be exceeded
	if minDist > limit {
		return 0
	}

	// TODO
	return 1
}
