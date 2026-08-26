package ns

func Default() *Namespace {
	space := New()
	_ = space.Register("A")
	_ = space.Register("B")
	return space
}
