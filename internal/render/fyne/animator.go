package fyne

import (
	"gameOfLife/internal/life"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
)

func animated(squares []*canvas.Rectangle, positions []position, w *life.World) {

	ticker := time.NewTicker(24 * time.Millisecond)
	defer ticker.Stop()

	for range ticker.C {
		for i := range positions {
			positions[i].w++
			positions[i].h++

			if positions[i].w >= w.Width {
				positions[i].w = 0
			}
			if positions[i].h >= w.Height {
				positions[i].h = 0
			}
		}

		fyne.Do(func() {
			for i := range positions {
				squares[i].Move(cellToPoss(positions[i].w, positions[i].h, w.SquareSize, w.SpaceSize))
			}
		})
	}
}
