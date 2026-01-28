package ezelife

import (
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
)

const (
	squareSize = float32(10)
	space      = float32(5)
)

func buildField(w, h float32, container *fyne.Container) {
	container.RemoveAll()
	var i, j float32
	for {
		if j*(squareSize+space)+space >= h-10 {
			break
		}
		sq := canvas.NewRectangle(color.RGBA{182, 122, 137, 225})
		sq.Resize(fyne.NewSquareSize(squareSize))
		x := i*(squareSize+space) + space
		y := j*(squareSize+space) + space
		sq.Move(fyne.NewPos(x, y))
		container.Add(sq)
		i++
		if i*(squareSize+space)+space >= w-10 {
			i = 0
			j++
		}
	}
}

type Point struct {
	x, y float32
}

func NewPoint(x, y float32) Point {
	return Point{
		x: x,
		y: y,
	}
}

func MovePoint(w, h float32, startPoints []Point, myWindow fyne.Window) {
	mContainer := container.NewWithoutLayout()
	buildField(w, h, mContainer)

	go animated(w, h, startPoints, mContainer, myWindow)
	myWindow.SetContent(mContainer)
}

func animated(w, h float32, points []Point, mContainer *fyne.Container, myWindow fyne.Window) {
	fillColor := color.RGBA{0, 0, 255, 255}

	movingSquare := make([]*canvas.Rectangle, len(points))

	for i := range points {
		sq := canvas.NewRectangle(fillColor)
		sq.Resize(fyne.NewSquareSize(squareSize))
		movingSquare[i] = sq
		mContainer.Add(sq)
	}

	for {
		for i, p := range points {
			x := p.x*(squareSize+space) + space
			y := p.y*(squareSize+space) + space

			sq := canvas.NewRectangle(fillColor)
			sq.Resize(fyne.NewSquareSize(squareSize))
			fyne.Do(func() {
				movingSquare[i].Move(fyne.NewPos(x, y))
			})

			points[i].x += 1
			points[i].y += 1

			if p.x*(squareSize+space)+space >= w-10 {
				p.x = 0
				points[i].x = 0
			}
			if p.y*(squareSize+space)+space >= h-10 {
				p.y = 0
				points[i].y = 0
			}
			for _, sq := range movingSquare {
				fyne.Do(func() {
					sq.Refresh()
				})
			}
		}
		time.Sleep(time.Millisecond * 100)
	}

}
