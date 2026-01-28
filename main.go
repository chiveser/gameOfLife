package main

import (
	"fmt"
	ezelife "gameOfLife/ezeLife"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
)

const (
	windoWidth  = float32(1020)
	windoHeight = float32(720)
)

func main() {
	myApp := app.New()
	myWindow := myApp.NewWindow("gameOfLife")
	myWindow.Resize(fyne.NewSize(windoWidth, windoHeight))

	points := []ezelife.Point{
		ezelife.NewPoint(10, 5),
		ezelife.NewPoint(15, 5),
		ezelife.NewPoint(9, 8),
		ezelife.NewPoint(16, 8),
		ezelife.NewPoint(10, 9),
		ezelife.NewPoint(15, 9),
		ezelife.NewPoint(11, 10),
		ezelife.NewPoint(14, 10),
		ezelife.NewPoint(12, 10),
		ezelife.NewPoint(13, 10),

		ezelife.NewPoint(30, 15),
		ezelife.NewPoint(35, 15),
		ezelife.NewPoint(29, 18),
		ezelife.NewPoint(36, 18),
		ezelife.NewPoint(30, 19),
		ezelife.NewPoint(35, 19),
		ezelife.NewPoint(31, 20),
		ezelife.NewPoint(34, 20),
		ezelife.NewPoint(32, 20),
		ezelife.NewPoint(33, 20),
	}
	ezelife.MovePoint(windoWidth, windoHeight, points, myWindow)
	myWindow.ShowAndRun()
	oopsy()
}

func oopsy() {
	fmt.Println("We end of life")
}
