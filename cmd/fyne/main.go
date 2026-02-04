package main

import (
	"fmt"
	contr "gameOfLife/internal/controler"
	"gameOfLife/internal/life"
	f "gameOfLife/internal/render/fyne"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
)

const (
	windowWidth  = 85
	windowHeight = 60
)

func main() {
	myApp := app.New()
	window := myApp.NewWindow("gameOfLife")

	world := life.NewWorld(windowWidth, windowHeight)
	window.Resize(fyne.NewSize(f.GetCellsSize(windowWidth), f.GetCellsSize(windowHeight)))
	world.AddBasicShapes()

	container := f.NewContainer()
	go contr.Start(world, container)

	window.SetContent(container)

	window.ShowAndRun()
	oopsy()
}

func oopsy() {
	fmt.Println("We end of life")
}
