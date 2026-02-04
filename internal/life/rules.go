package life

func checkLife(n int, alive bool) bool {
	return (alive && (n == 2 || n == 3) || (!alive && n == 3))
}
