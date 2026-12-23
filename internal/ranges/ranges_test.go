package ranges_test

import (
	"testing"

	"github.com/klarlanguage/klar/internal/lexer"
	"github.com/klarlanguage/klar/internal/ranges"
)

func TestRange_PosIn(t *testing.T) {
	tests := []struct {
		name string
		rang ranges.Range
		pos  ranges.Position
		want bool
	}{
		{"BasicInside", ranges.NewRange(1, 3, 5, 4), lexer.Position{3, 6}, true},
		{"BasicOutside", ranges.NewRange(1, 3, 5, 4), lexer.Position{8, 1}, false},
		{"EqualToStart", ranges.NewRange(1, 3, 5, 4), lexer.Position{1, 3}, true},
		{"OnStartLine", ranges.NewRange(1, 3, 5, 4), lexer.Position{1, 6}, true},
		{"OnStartLineOutside", ranges.NewRange(1, 13, 5, 4), lexer.Position{1, 5}, false},
		{"OnEndLine", ranges.NewRange(1, 3, 5, 4), lexer.Position{5, 3}, true},
		{"OnEndLineOutside", ranges.NewRange(1, 3, 5, 4), lexer.Position{5, 13}, false},
		{"EqualToEnd", ranges.NewRange(1, 3, 5, 4), lexer.Position{5, 4}, false},
		{"SingleLineInside", ranges.NewRange(5, 6, 5, 20), lexer.Position{5, 12}, true},
		{"SingleLineOutside", ranges.NewRange(5, 6, 5, 20), lexer.Position{5, 23}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.rang.PosIn(tt.pos)
			if got != tt.want {
				t.Errorf("PosIn() = %v, want %v", got, tt.want)
			}
		})
	}
}
