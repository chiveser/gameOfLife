package fyne

import (
	"image/color"

	"gameOfLife/internal/life"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
)

const (
	squareSize = float32(10.0)
	spaceSize  = float32(2.0)
)

func cellToPoss(x, y int) fyne.Position {
	return fyne.NewPos(
		float32(x)*(squareSize+spaceSize),
		float32(y)*(squareSize+spaceSize),
	)
}

func GetCellsSize(count int) float32 {
	return float32(count) * (squareSize + spaceSize)
}

func NewContainer() *fyne.Container {
	return container.NewWithoutLayout()
}

func PrintCells(w *life.World, container *fyne.Container) {
	fillColor := color.RGBA{255, 010, 024, 255}

	for i := range w.Cells {
		for j := range w.Cells[i] {
			if w.Cells[i][j] {
				sq := canvas.NewRectangle(fillColor)
				sq.Resize(fyne.NewSquareSize(squareSize))

				sq.Move(cellToPoss(i, j))
				container.Add(sq)
			}
		}
	}
}

// func renderMap(w *life.World, container *fyne.Container) {
// 	for i := range w.Width {
// 		for j := range w.Height {
// 			sq := canvas.NewRectangle(color.RGBA{100, 187, 209, 255})
// 			sq.Resize(fyne.NewSquareSize(squareSize))

// 			sq.Move(cellToPoss(i, j))
// 			container.Add(sq)
// 		}
// 	}
// }
