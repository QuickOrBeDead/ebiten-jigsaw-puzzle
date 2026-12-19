package common

// PuzzleMeta describes a single puzzle entry in assets/pictures/puzzles.json.
type PuzzleMeta struct {
	File       string `json:"file"`
	Name       string `json:"name"`
	Category   string `json:"category"`
	Difficulty string `json:"difficulty"`
}

// PuzzleManifest is the parsed structure of assets/pictures/puzzles.json.
type PuzzleManifest struct {
	Categories []string     `json:"categories"`
	Puzzles    []PuzzleMeta `json:"puzzles"`
}

// LoadPuzzleManifest reads and parses the embedded puzzle manifest.
func LoadPuzzleManifest() (PuzzleManifest, error) {
	var m PuzzleManifest
	err := Resources.LoadJSON("pictures/puzzles.json", &m)
	return m, err
}

// FindNextPuzzle returns the puzzle immediately following currentKey in the manifest.
func FindNextPuzzle(currentKey string) (PuzzleMeta, bool) {
	if currentKey == "" {
		return PuzzleMeta{}, false
	}
	m, err := LoadPuzzleManifest()
	if err != nil {
		return PuzzleMeta{}, false
	}
	for i, p := range m.Puzzles {
		if p.File == currentKey && i+1 < len(m.Puzzles) {
			return m.Puzzles[i+1], true
		}
	}
	return PuzzleMeta{}, false
}
