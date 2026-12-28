package ast

// Visitor defines the interface for traversing an AST using the Visitor pattern.
// If Visit returns a non-nil Visitor w, Walk invokes w on each child node of node,
// followed by a call to w.Visit(nil).
type Visitor interface {
	Visit(node Node) (w Visitor)
}

// Walk traverses an AST in depth-first pre-order starting at node.
// It does nothing if v or node is nil.
func Walk(v Visitor, node Node) {
	if v == nil || node == nil {
		return
	}
	if v = v.Visit(node); v == nil {
		return
	}

	switch n := node.(type) {
	case *DocumentNode:
		if n == nil {
			break
		}
		for _, p := range n.Paragraphs {
			if p != nil {
				Walk(v, p)
			}
		}
	case *ParagraphNode:
		if n == nil {
			break
		}
		for _, s := range n.Sentences {
			if s != nil {
				Walk(v, s)
			}
		}
	case *SentenceNode:
		if n == nil {
			break
		}
		for _, ph := range n.Phrases {
			if ph != nil {
				Walk(v, ph)
			}
		}
	case *PhraseNode:
		// Leaf node: no child AST nodes to traverse.
	}

	v.Visit(nil)
}
