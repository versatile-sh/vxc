package protogetter

import "go/token"

type posFilter struct {
	positions       map[token.Pos]struct{}
	alreadyReplaced map[string]map[int][2]int
}

func newPosFilter() *posFilter {
	return &posFilter{
		positions:       make(map[token.Pos]struct{}),
		alreadyReplaced: make(map[string]map[int][2]int),
	}
}

func (f *posFilter) isFiltered(pos token.Pos) bool {
	_, ok := f.positions[pos]
	return ok
}

func (f *posFilter) addPos(pos token.Pos) {
	f.positions[pos] = struct{}{}
}

func (f *posFilter) isAlreadyReplaced(fset *token.FileSet, pos, end token.Pos) bool {
	filePos := fset.Position(pos)
	fileEnd := fset.Position(end)

	lines, ok := f.alreadyReplaced[filePos.Filename]
	if !ok {
		return false
	}

	lineRange, ok := lines[filePos.Line]
	if !ok {
		return false
	}

	return lineRange[0] <= filePos.Offset && fileEnd.Offset <= lineRange[1]
}

func (f *posFilter) addAlreadyReplaced(fset *token.FileSet, pos, end token.Pos) {
	filePos := fset.Position(pos)
	fileEnd := fset.Position(end)

	lines, ok := f.alreadyReplaced[filePos.Filename]
	if !ok {
		lines = make(map[int][2]int)
		f.alreadyReplaced[filePos.Filename] = lines
	}

	lineRange, ok := lines[filePos.Line]
	if ok && lineRange[0] <= filePos.Offset && fileEnd.Offset <= lineRange[1] {
		return
	}

	lines[filePos.Line] = [2]int{filePos.Offset, fileEnd.Offset}
}
