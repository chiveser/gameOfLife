package main

import (
	"fmt"
	"gameOfLife/internal/life"
	f "gameOfLife/internal/render/fyne"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
)

const (
	windoWidth  = 1100
	windoHeight = 720
	squareSize  = float32(10.0)
	spaceSize   = float32(2.0)
)

func main() {
	myApp := app.New()
	window := myApp.NewWindow("gameOfLife")
	world := life.NewWord(int(windoWidth/squareSize), int(windoHeight/squareSize), squareSize, spaceSize)
	world.AddCell(50, 50)
	//rgba(114, 187, 209, 1)
	window.Resize(fyne.NewSize(windoWidth, windoHeight))

	container := f.FilingWorld(world)
	window.SetContent(&container)

	window.ShowAndRun()
	oopsy()
}

func oopsy() {
	fmt.Println("We end of life")
}
