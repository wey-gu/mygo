package ui

import (
	"bytes"
	"testing"
	"time"
)

// An image drawn when it is asked for is the one drawn with its frame.
func TestPaintOnImage(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	shots := func(late bool) (out [][]byte) {
		PaintOnImage = late
		defer func() { PaintOnImage = false }()
		n := 0
		tt := NewTesterWith(func(c *Context) {
			Button(c, "Add").OnClick(func() { n++ })
			for range n {
				Text(c, "row")
			}
		}, 200, 200, TesterOptions{Now: now})
		out = append(out, bytes.Clone(tt.Image().Pix))
		for range 3 {
			if err := tt.Click("Add"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
		}
		return append(out, bytes.Clone(tt.Image().Pix))
	}
	a, b := shots(false), shots(true)
	for i := range a {
		if !bytes.Equal(a[i], b[i]) {
			t.Errorf("image %d differs", i)
		}
	}
	if bytes.Equal(a[0], a[1]) {
		t.Error("the clicks changed nothing")
	}
}
