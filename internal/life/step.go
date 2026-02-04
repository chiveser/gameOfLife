package life

import "fmt"

func (w *World) Step() {
	next := make([][]bool, w.Width)
	for i := range next {
		next[i] = make([]bool, w.Height)
	}

	for x := range w.Width {
		for y := range w.Height {
			neighbors := w.countNeighbors(x, y)

			next[x][y] = checkLife(neighbors, w.Cells[x][y])
		}
	}
	w.Cells = next
}

func (w *World) countNeighbors(x, y int) int {
	count := 0
	fmt.Println("step")
	for dx := -1; dx <= 1; dx++ {
		for dy := -1; dy <= 1; dy++ {
			if dx == 0 && dy == 0 {
				continue
			}

			nx := x + dx
			ny := y + dy

			if nx >= 0 && nx < w.Width &&
				ny >= 0 && ny < w.Height &&
				w.Cells[nx][ny] {
				count++
			}
		}
	}

	return count
}
