package markdown

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/text"
)

func TestTable(t *testing.T) {
	md := goldmark.New(goldmark.WithRenderer(NewRenderer()), goldmark.WithExtensions(extension.Table))
	for _, tc := range []struct {
		name, source, want string
	}{
		{
			"alignments and missing cell",
			"A | B | C | D\n--- | :- | :-: | -:\n**bold** | [link](url) | x\n",
			"| A | B | C | D |\n| --- | :--- | :---: | ---: |\n| **bold** | [link](url) | x |  |\n",
		},
		{
			"escaped pipes",
			"| a\\|b | `x\\|y\\|z` |\n| --- | --- |\n| **c\\|d** | `e\\\\|f` |\n",
			"| a\\|b | `x\\|y\\|z` |\n| --- | --- |\n| **c\\|d** | `e\\\\|f` |\n",
		},
		{
			"blockquote",
			"> intro\n>\n> | head |\n> | --- |\n> | item |\n>\n> after",
			"> intro\n>\n> | head |\n> | --- |\n> | item |\n>\n> after\n",
		},
		{
			"header only",
			"before\n\n| head |\n| --- |\n\nafter",
			"before\n\n| head |\n| --- |\n\nafter\n",
		},
		{
			"adjacent tables",
			"| a |\n| --- |\n\n| b |\n| --- |\n",
			"| a |\n| --- |\n\n| b |\n| --- |\n",
		},
		{
			"no blank before header",
			"before\n| head |\n| --- |\n",
			"before\n| head |\n| --- |\n",
		},
		{
			"plain code span after table",
			"`a|b`\n",
			"`a|b`\n",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := []byte(tc.source)
			for range 2 {
				var out bytes.Buffer
				assert.NoError(t, md.Convert(input, &out))
				assert.Equal(t, tc.want, out.String())
				input = out.Bytes()
			}
		})
	}
}

func TestTableExtensionOrder(t *testing.T) {
	md := goldmark.New(goldmark.WithExtensions(extension.Table, NewExtension()))
	var out bytes.Buffer
	assert.NoError(t, md.Convert([]byte("a | b\n--- | ---"), &out))
	assert.Equal(t, "| a | b |\n| --- | --- |\n", out.String())
}

func TestTransformedTable(t *testing.T) {
	md := goldmark.New(goldmark.WithExtensions(NewExtension(), extension.Table))
	source := []byte("before\n| head |\n| --- |\n")
	doc := md.Parser().Parse(text.NewReader(source))
	header := doc.LastChild().FirstChild()
	cell := header.FirstChild()
	cell.ReplaceChild(cell, cell.FirstChild(), ast.NewString([]byte("a|b")))

	// A generated header may have no source position.
	for _, pos := range []int{-1, 0} {
		header.SetPos(pos)
		var out bytes.Buffer
		assert.NoError(t, md.Renderer().Render(&out, source, doc))
		assert.Equal(t, "before\n| a\\|b |\n| --- |\n", out.String())
	}
}
