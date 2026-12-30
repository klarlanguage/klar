package analysis

import (
	"testing"

	"github.com/klarlanguage/klar/internal/klarerrs"
	"github.com/klarlanguage/klar/internal/ranges"
)

func TestChecker_checkCommonPatternVars(t *testing.T) {
	t.Run("MissingDeclaration", func(t *testing.T) {
		c := AnalyzeString(t, `when errors {
    [_, name] | [] | [_] -> {}
}`)
		if len(c.Errors) != 1 {
			t.Errorf("expected 1 error, got %d:", len(c.Errors))
			printErrors(t, c.Errors)
		}
		err := c.Errors[0]
		if err.Code != klarerrs.ErrUncommonWhenVars {
			t.Errorf("expected error code %s, got %s", klarerrs.ErrUncommonWhenVars, err.Code)
		}
		if err.Name != "name" {
			t.Errorf("expected err.Name to be 'name', got %q", err.Name)
		}
		if len(err.Highlights) != 1 {
			t.Errorf("expected error to have 1 highlight, got %d", len(err.Highlights))
		}
		expectedHighlightRange := ranges.NewRange(2, 17, 2, 25)
		if err.Highlights[0].Range != expectedHighlightRange {
			t.Errorf("expected highlight to have range %s, got %s",
				expectedHighlightRange, err.Highlights[0].Range,
			)
		}
	})
}
