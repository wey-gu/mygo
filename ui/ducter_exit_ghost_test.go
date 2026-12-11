package ui_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestDucterLateKeyInsideExit(t *testing.T) {
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		if !open {
			return
		}
		panel := ui.Box(c).Size(100, 60).Transition(ui.ElementTransition{
			ExitDuration: 200 * time.Millisecond,
			Exit:         &ui.Motion{Opacity: 0},
		})
		panel.Children(func() {
			item := ui.Box(c).Key("item").Size(50, 30).Label("item") // ui.Box(c.Key("item")) does not panic
			item.Children(func() { ui.Box(c).Size(10, 10) })
			if item.Clicked() {
				open = false
			}
		})
	}, 200, 120)
	tt.Frame()
	if err := tt.Click("item"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
}
