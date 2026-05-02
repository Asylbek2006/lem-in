package funcs

type Room struct {
	Name      string
	X, Y      int
	Neighbors []*Room
	Index     int
}

type Graph struct {
	Ants          int
	Rooms         []*Room
	NameToRoom    map[string]*Room
	CoordUsed     map[[2]int]bool
	Start, End    *Room
	OriginalLines []string
}
