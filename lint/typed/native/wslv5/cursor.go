package wslv5

import (
	"go/ast"
)

type stmtCursor struct {
	currentIdx int
	statements []ast.Stmt
	checkType  checkKind

	rbraceLine int
}

func newCursor(statements []ast.Stmt) *stmtCursor {
	return &stmtCursor{
		currentIdx: -1,
		statements: statements,
	}
}

func newBlockCursor(statements []ast.Stmt, rbraceLine int) *stmtCursor {
	return &stmtCursor{
		currentIdx: -1,
		statements: statements,
		rbraceLine: rbraceLine,
	}
}

func (c *stmtCursor) SetChecker(ct checkKind) {
	c.checkType = ct
}

func (c *stmtCursor) NextNode() ast.Node {
	defer c.Save()()

	var nextNode ast.Node
	if c.Next() {
		nextNode = c.Stmt()
	}

	return nextNode
}

func (c *stmtCursor) Next() bool {
	if c.currentIdx >= len(c.statements)-1 {
		return false
	}

	c.currentIdx++

	return true
}

func (c *stmtCursor) Previous() bool {
	if c.currentIdx <= 0 {
		return false
	}

	c.currentIdx--

	return true
}

func (c *stmtCursor) PreviousNode() ast.Node {
	defer c.Save()()

	var previousNode ast.Node
	if c.Previous() {
		previousNode = c.Stmt()
	}

	return previousNode
}

func (c *stmtCursor) Stmt() ast.Stmt {
	return c.statements[c.currentIdx]
}

func (c *stmtCursor) Save() func() {
	idx := c.currentIdx

	return func() {
		c.currentIdx = idx
	}
}

func (c *stmtCursor) Len() int {
	return len(c.statements)
}

func (c *stmtCursor) Nth(n int) ast.Stmt {
	return c.statements[n]
}

func (c *stmtCursor) NthPrevious(n int) ast.Node {
	idx := c.currentIdx - n
	if idx < 0 {
		return nil
	}

	return c.statements[idx]
}
