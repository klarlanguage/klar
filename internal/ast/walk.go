package ast

// TODO: A lot of this will be useful for Klon ASTs. We could maybe make [Cursor]
// generic so Klon and Klar ASTs can use different Node interfaces.

// A Visitor is a function that is called for each node in the AST.
//
// A [StopCode] can be returned to control how parent and child nodes are
// walked. StopCode can be one of: [ContinueWalk], [StopWalk], [SkipChildren],
// [SkipParent], or [SkipList].
type Visitor func(c *Cursor) StopCode

// StopCode is a code that is returned by a visitor to control the walk.
type StopCode int

const (
	ContinueWalk StopCode = iota
	StopWalk              // Stop the walk
	SkipChildren          // Skip the children of the current node
	SkipParent            // Skip the rest of the parent node
	SkipList              // Skip the rest of the items in the list (only if it is the parent)
)

// A Cursor points to a node in the AST. A Cursor is returned by passed
// to [Visitor] functions by [Node.Walk].
type Cursor struct {
	parent      *Cursor
	node        Node
	depth       int
	fieldI      int // Index of the current field in parent Node struct
	*cursorList     // If the cursor points to a list item
}

type cursorList struct {
	index      int
	prev, next *Cursor
}

// Node returns the node c points to.
func (c *Cursor) Node() Node { return c.node }

// Parent returns the parent cursor.
func (c *Cursor) Parent() *Cursor { return c.parent }

// Depth returns the depth of the current cursor since the walk started.
func (c *Cursor) Depth() int { return c.depth }

// IsList reports whether the current cursor points to an item in a slice.
func (c *Cursor) IsList() bool { return c.cursorList != nil }

// FieldIndex returns the index of the field containing c.Node() in its parent.
func (c *Cursor) FieldIndex() int { return c.fieldI }

// Contains reports whether c2 is a descendant of c.
func (c *Cursor) Contains(c2 *Cursor) bool { return false }

// Index returns the index of the current cursor in the list.
func (l *cursorList) Index() int { return l.index }

// Next returns a [Cursor] to the next item in the list.
func (l *cursorList) Next() *Cursor { return l.next }

// Prev returns a [Cursor] to the previous item in the list.
func (l *cursorList) Prev() *Cursor { return l.prev }

// Items returns an iterator over the items in the list.
func (l *cursorList) Items(yield func(int, *Cursor) bool) {}

// TODO: delete, replace, insert{Before,After}

type walkItem interface {
	fieldIndex() int
	isList() bool
	items(yield func(int, Node) bool)
}

// A walkSlice represents a struct field that is a slice of [Node].
type walkSlice[T Node] struct {
	index int
	nodes []T
}

func (w walkSlice[T]) isList() bool    { return true }
func (w walkSlice[T]) fieldIndex() int { return w.index }
func (w walkSlice[T]) items(yield func(int, Node) bool) {
	for i, item := range w.nodes {
		if !yield(i, item) {
			return
		}
	}
}

// A walkField represents a struct field with a [Node] type.
type walkField struct {
	index int
	node  Node
}

func (w walkField) isList() bool    { return false }
func (w walkField) fieldIndex() int { return w.index }
func (w walkField) items(yield func(int, Node) bool) {
	yield(w.index, w.node)
}

// walkFields walks the fields f of node n. c is the previous cursor
// (not for node n), and it may be nil.
func walkFields(v Visitor, n Node, c *Cursor, f ...walkItem) StopCode {
	// Visit the parent, n
	pc := &Cursor{parent: c, node: n}
	if c != nil {
		pc.depth = c.depth + 1
		pc.fieldI = c.fieldI
		pc.cursorList = c.cursorList
	}
	switch v(pc) {
	case StopWalk:
		return StopWalk
	case SkipChildren:
		return ContinueWalk
	case SkipParent:
		return SkipChildren
	case SkipList:
		return SkipList
	case ContinueWalk:
	}

	// Fields of the node (children)
childrenLoop:
	for _, child := range f {
		if !child.isList() {
			field := child.(walkField)
			if isNilNode(field.node) {
				continue // Go's AST walker skips nil nodes
			}
			// Single Node
			switch field.node.Walk(v, pc) {
			case StopWalk:
				return StopWalk
			case SkipChildren, SkipList:
				return ContinueWalk
			case SkipParent:
				return ContinueWalk
			case ContinueWalk:
			}
			continue childrenLoop
		}

		// Slice of Nodes
		var prevItem *Cursor
	listLoop:
		for i, li := range child.items {
			if isNilNode(li) {
				continue
			}
			// Parent cursor of the list item
			c := &Cursor{
				parent:     pc,
				fieldI:     child.fieldIndex(),
				depth:      pc.depth, // Depth will increase later
				cursorList: &cursorList{index: i, prev: prevItem},
				node:       li,
			}
			prevItem = c
			// TODO: Provide next to c.cursorList, and check if these stop codes
			// are doing the right thing
			switch li.Walk(v, c) {
			case StopWalk:
				return StopWalk
			case SkipChildren:
				continue listLoop
			case SkipList:
				break listLoop
			case SkipParent:
				return ContinueWalk
			case ContinueWalk:
			}
		}
	}
	return ContinueWalk
}

// isNilNode reports whether n is nil.
func isNilNode(n Node) bool {
	// A value [Identifier] implements [Node], so calling its methods on
	// a nil pointer panics.
	if id, ok := n.(*Identifier); ok {
		return id == nil
	}
	return n == nil || n.IsNil()
}
