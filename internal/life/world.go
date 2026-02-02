package life

type World struct {
	Width, Height         int
	SquareSize, SpaceSize float32
	Cells                 [][]int
}

func NewWord(width, height int, sqSize, spaceSize float32) *World {
	cells := make([][]int, width)
	for i := range width {
		cells[i] = make([]int, height)
		for j := range height {
			cells[i][j] = 0
		}
	}
	return &World{
		Width:      width,
		Height:     height,
		SquareSize: sqSize,
		SpaceSize:  spaceSize,
		Cells:      cells,
	}
}

func (w *World) AddCell(x, h int) {
	w.Cells[x][h] = 1
}
