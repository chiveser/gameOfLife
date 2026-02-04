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

	// Glider
	world.Cells[40][40] = true
	world.Cells[41][41] = true
	world.Cells[41][42] = true
	world.Cells[40][42] = true
	world.Cells[39][42] = true

	// Blinker
	world.Cells[10][10] = true
	world.Cells[11][10] = true
	world.Cells[12][10] = true

	// Toad
	world.Cells[30][30] = true
	world.Cells[31][30] = true
	world.Cells[32][30] = true
	world.Cells[29][31] = true
	world.Cells[30][31] = true
	world.Cells[31][31] = true

	// Lightweight Spaceship (LWSS)
	world.Cells[20][20] = true
	world.Cells[21][20] = true
	world.Cells[22][20] = true
	world.Cells[23][20] = true

	world.Cells[19][21] = true
	world.Cells[23][21] = true

	world.Cells[23][22] = true

	world.Cells[19][23] = true
	world.Cells[22][23] = true

	container := f.NewContainer()
	go contr.Start(world, container)

	window.SetContent(container)

	window.ShowAndRun()
	oopsy()
}

func oopsy() {
	fmt.Println("We end of life")
}
