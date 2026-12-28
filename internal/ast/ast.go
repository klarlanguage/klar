package ast

import (
	"slices"

	"github.com/klarlanguage/klar/internal/lexer"
	"github.com/klarlanguage/klar/internal/module/imports"
	"github.com/klarlanguage/klar/internal/ranges"
)

//go:generate ./generate_ast_nodes.sh

// All AST tokens implement the Node interface.
type Node interface {
	// Returns the [ranges.Range] where the node occurs in its file.
	GetRange() ranges.Range
	SetPos(start, end lexer.Position)
	// Returns whether the node is equal to b, disregarding [BaseNode]s and positions.
	Equal(b Node) bool
	// Recursively visits the node's non-nil fields of type [Node], calling v for
	// each descendant's [Cursor]. v's [StopCode] can be returned to control how
	// descendants are walked, including stopping early.
	Walk(v Visitor, parent *Cursor) StopCode
	// Returns whether the underlying type is nil. Most Nodes are implemented by
	// pointers, and the Node != nil even if the underlying type is a nil pointer.
	IsNil() bool
}

// All EOS-terminated statement AST tokens implement the Statement interface.
type Statement interface {
	Node
	stmt()
}

// All expression AST tokens implement the Expression interface.
type Expression interface {
	Node
	expr()
}

type Type interface {
	Node
	_type()
}

// Keywords that are used before declarations.
var Modifiers = []lexer.TokenType{lexer.Public}

// Primitives
type PrimitiveTypeName int

const (
	PrimitiveAny     PrimitiveTypeName = iota // Any
	PrimitiveString                           // String
	PrimitiveInt                              // Int
	PrimitiveFloat                            // Float
	PrimitiveBool                             // Bool
	PrimitiveNothing                          // Nothing
	PrimitiveResult                           // Result
	PrimitiveError                            // Error
)

var PrimitiveTypeMap = map[string]PrimitiveTypeName{
	"Any":     PrimitiveAny,
	"String":  PrimitiveString,
	"Int":     PrimitiveInt,
	"Float":   PrimitiveFloat,
	"Bool":    PrimitiveBool,
	"Nothing": PrimitiveNothing,
	"Result":  PrimitiveResult,
	"Error":   PrimitiveError,
}

func (pt PrimitiveTypeName) String() string {
	return map[PrimitiveTypeName]string{
		PrimitiveAny:     "Any",
		PrimitiveString:  "String",
		PrimitiveInt:     "Int",
		PrimitiveFloat:   "Float",
		PrimitiveBool:    "Bool",
		PrimitiveNothing: "Nothing",
		PrimitiveResult:  "Result",
		PrimitiveError:   "Error",
	}[pt]
}

func (p *Program) Deps(yield func(imports.ImportPath) bool) {
	for _, stmt := range p.Body {
		imp, ok := stmt.(*ImportStatement)
		if !ok || !yield(imp.Module) {
			return
		}
	}
}

// Unparen removes consecutive parentheses from the provided expression.
// If expr is not a [*ParenExpression], Unparen returns expr unchanged.
func Unparen(expr Expression) Expression {
	for {
		paren, ok := expr.(*ParenExpression)
		if !ok {
			return expr
		}
		expr = paren.Expression
	}
}

// Unparen removes consecutive parentheses from the provided type.
// If t is not a [*ParenType], UnparenType returns t unchanged.
func UnparenType(t Type) Type {
	for {
		paren, ok := t.(*ParenType)
		if !ok {
			return t
		}
		t = paren.Type
	}
}

func EqualNodeSlices[T Node](a, b []T) bool {
	// Go generic inference being dumb
	return slices.EqualFunc(a, b, func(a, b T) bool { return T.Equal(a, b) })
}

func equalPointers[T any](a, b *T, equal func(T, T) bool) bool {
	if a == nil || b == nil {
		return a == b
	}
	return equal(*a, *b)
}

func equalSlicePointers[T any](a, b *[]T, equalElem func(T, T) bool) bool {
	if a == nil || b == nil {
		return a == b
	}
	return slices.EqualFunc(*a, *b, equalElem)
}

func equalNodePointers[T Node](a, b *T) bool {
	if a == nil || b == nil {
		return a == b
	}
	return T.Equal(*a, *b)
}

// ClosestChild returns the [*Cursor] of the closest Node to p, or nil if p
// isn't contained in n.
func ClosestChild(n Node, p lexer.Position) *Cursor {
	var closest *Cursor
	n.Walk(func(c *Cursor) StopCode {
		if !c.node.GetRange().PosIn(p) {
			return SkipChildren
		}
		closest = c
		return ContinueWalk
	}, nil)
	return closest
}
