package fyne

import (
	"image/color"

	"gameOfLife/internal/life"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
)

type position struct {
	w, h int
}

func newPosition(x, y int) position {
	return position{
		w: x,
		h: y,
	}
}

func cellToPoss(x, y int, squareSize, spaceSize float32) fyne.Position {
	return fyne.NewPos(
		float32(x)*(squareSize+spaceSize),
		float32(y)*(squareSize+spaceSize),
	)
}

func FilingWorld(world *life.World) fyne.Container {
	container := container.NewWithoutLayout()
	renderMap(world, container)
	squares, positions := setFirstGen(world, container)
	go animated(squares, positions, world)
	return *container
}

func setFirstGen(world *life.World, container *fyne.Container) ([]*canvas.Rectangle, []position) {
	fillColor := color.RGBA{255, 010, 024, 255}
	squares := make([]*canvas.Rectangle, 0)
	positions := make([]position, 0)
	// fillColor := color.Black

	for x := range world.Cells {
		for y := range world.Cells[x] {
			if world.Cells[x][y] == 1 {
				positions = append(positions, newPosition(x, y))
				sq := canvas.NewRectangle(fillColor)
				sq.Resize(fyne.NewSquareSize(world.SquareSize))
				squares = append(squares, sq)
				sq.Move(cellToPoss(x, y, world.SquareSize, world.SpaceSize))
				container.Add(sq)
			}
		}
	}
	return squares, positions
}

func renderMap(world *life.World, container *fyne.Container) {
	// var i, j float32

	for x := range world.Cells {
		for y := range world.Cells[x] {
			sq := canvas.NewRectangle(color.RGBA{100, 187, 209, 255})
			sq.Resize(fyne.NewSquareSize(world.SquareSize))

			sq.Move(cellToPoss(x, y, world.SquareSize, world.SpaceSize))
			container.Add(sq)
		}
	}
}
