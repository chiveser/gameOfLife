package life

type World struct {
	Width, Height int
	Cells         [][]bool
}

func NewWorld(width, height int) *World {
	cells := make([][]bool, width)
	for i := range cells {
		cells[i] = make([]bool, height)
	}

	return &World{
		Width:  width,
		Height: height,
		Cells:  cells,
	}
}
