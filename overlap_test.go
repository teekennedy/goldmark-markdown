package markdown

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/yuin/goldmark"
)

// pausedOutput pauses a render after a specific line without relying on timing.
type pausedOutput struct {
	bytes.Buffer
	lines  int
	paused chan struct{}
	resume chan struct{}
}

func (w *pausedOutput) Write(p []byte) (int, error) {
	n, err := w.Buffer.Write(p)
	w.lines--
	if w.lines == 0 {
		close(w.paused)
		<-w.resume
	}
	return n, err
}

func TestOverlappingRenders(t *testing.T) {
	md := goldmark.New(goldmark.WithRenderer(NewRenderer()))
	start := func(source string, lines int) (*pausedOutput, <-chan error) {
		w := &pausedOutput{lines: lines, paused: make(chan struct{}), resume: make(chan struct{})}
		done := make(chan error, 1)
		go func() { done <- md.Convert([]byte(source), w) }()
		select {
		case <-w.paused:
		case err := <-done:
			t.Fatalf("render ended before line %d: %v", lines, err)
		}
		return w, done
	}

	// Let a plain paragraph finish while the quoted paragraph separator is
	// being written. With a shared render context, the final 'x' is read
	// from the quote's source (a space) and written as another quoted line.
	const plain = "abcde\nx"
	const quote = "> this is a quotation that is\n> very long\n> \n> -- <cite>The Author, **their book**</cite>"
	a, doneA := start(plain, 1)
	b, doneB := start(quote, 3)
	close(a.resume)
	assert.NoError(t, <-doneA)
	close(b.resume)
	assert.NoError(t, <-doneB)
	assert.Equal(t, plain+"\n", a.String())
	assert.Equal(t, "> this is a quotation that is\n> very long\n>\n> -- <cite>The Author, **their book**</cite>\n", b.String())
}
