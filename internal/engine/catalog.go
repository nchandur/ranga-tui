package engine

// static metadata
type Info struct {
	ID     string // stable identifier
	Name   string // display name
	Binary string // filename inside engines directory
	Elo    int    // approximate strength
	Blurb  string // one-line description
}

// returns all selectable engines
func Catalog() []Info {
	return []Info{
		{
			ID:     "rookie",
			Name:   "Rookie",
			Binary: "rookie",
			Elo:    800,
			Blurb:  "Placeholder: plays quickly and loosely.",
		},
		{
			ID:     "club",
			Name:   "Club Player",
			Binary: "club",
			Elo:    1500,
			Blurb:  "Placeholder: solid but beatable.",
		},
		{
			ID:     "master",
			Name:   "Master",
			Binary: "master",
			Elo:    2300,
			Blurb:  "Placeholder: punishes mistakes.",
		},
	}
}

func ByID(id string) (Info, bool) {
	for _, e := range Catalog() {
		if e.ID == id {
			return e, true
		}
	}
	return Info{}, false
}
