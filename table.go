package markdown

import (
	"bytes"

	"github.com/yuin/goldmark/ast"
	extast "github.com/yuin/goldmark/extension/ast"
)

// Goldmark replaces a paragraph with a table without copying its blank-line
// flag. Check the line before the header, ignoring blockquote prefixes.
func (r *Renderer) blankBeforeTable(pos int) bool {
	if pos < 0 || pos > len(r.rc.source) {
		return false
	}
	end := bytes.LastIndexByte(r.rc.source[:pos], '\n')
	if end < 0 {
		return false
	}
	start := bytes.LastIndexByte(r.rc.source[:end], '\n') + 1
	return len(bytes.Trim(r.rc.source[start:end], " \t\r>")) == 0
}

func (r *Renderer) renderTableRow(node ast.Node, entering bool) ast.WalkStatus {
	w := r.rc.writer
	if entering {
		w.WriteBytes([]byte("|"))
		return ast.WalkContinue
	}
	w.EndLine()
	if node.Kind() == extast.KindTableHeader {
		w.WriteBytes([]byte("|"))
		for cell := node.FirstChild(); cell != nil; cell = cell.NextSibling() {
			switch cell.(*extast.TableCell).Alignment {
			case extast.AlignLeft:
				w.WriteBytes([]byte(" :--- |"))
			case extast.AlignCenter:
				w.WriteBytes([]byte(" :---: |"))
			case extast.AlignRight:
				w.WriteBytes([]byte(" ---: |"))
			default:
				w.WriteBytes([]byte(" --- |"))
			}
		}
		w.EndLine()
	}
	return ast.WalkContinue
}

func (r *Renderer) renderTableCell(node ast.Node, entering bool) ast.WalkStatus {
	r.rc.inTableCell = entering
	if entering {
		r.rc.writer.WriteBytes([]byte(" "))
	} else {
		r.rc.writer.WriteBytes([]byte(" |"))
	}
	return ast.WalkContinue
}
