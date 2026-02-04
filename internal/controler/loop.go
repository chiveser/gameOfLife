package controler

import (
	"gameOfLife/internal/life"
	f "gameOfLife/internal/render/fyne"
	"time"

	"fyne.io/fyne/v2"
)

func Start(w *life.World, c *fyne.Container) {
	ticker := time.NewTicker(24 * time.Millisecond)
	defer ticker.Stop()

	for range ticker.C {
		fyne.Do(func() {
			c.RemoveAll()
			f.PrintCells(w, c)
			c.Refresh()
		})
		w.Step()
	}
}
