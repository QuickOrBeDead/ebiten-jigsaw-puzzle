package common

import "time"

const NumSaveSlots = 3

type Difficulty string

const (
	DifficultyEasy   Difficulty = "easy"
	DifficultyMedium Difficulty = "medium"
	DifficultyHard   Difficulty = "hard"
)

func (d Difficulty) PieceCount() int {
	switch d {
	case DifficultyMedium:
		return 90
	case DifficultyHard:
		return 120
	default:
		return 60
	}
}

func (d Difficulty) Label() string {
	switch d {
	case DifficultyMedium:
		return "Medium"
	case DifficultyHard:
		return "Hard"
	default:
		return "Easy"
	}
}

type PuzzleProgress struct {
	Completed bool  `json:"completed"`
	BestScore int32 `json:"best_score"`
	Stars     int   `json:"stars"`
	BestTime  int64 `json:"best_time"`
	BestMoves int   `json:"best_moves"`
}

type SaveSlot struct {
	Used       bool                      `json:"used"`
	Name       string                    `json:"name"`
	Difficulty Difficulty                `json:"difficulty"`
	LastPlayed int64                     `json:"last_played"`
	Puzzles    map[string]PuzzleProgress `json:"puzzles"`
}

type SaveData struct {
	Slots      [NumSaveSlots]SaveSlot `json:"slots"`
	ActiveSlot int                    `json:"active_slot"`
}

var saveData *SaveData

func init() {
	saveData = &SaveData{ActiveSlot: -1}
	initSaveStorage()
}

func GetSaveData() *SaveData {
	return saveData
}

func (s *SaveSlot) ensureMap() {
	if s.Puzzles == nil {
		s.Puzzles = make(map[string]PuzzleProgress)
	}
}

func (s *SaveSlot) TotalPoints() int32 {
	var total int32
	for _, p := range s.Puzzles {
		total += p.BestScore
	}
	return total
}

func (s *SaveSlot) TotalStars() int {
	total := 0
	for _, p := range s.Puzzles {
		total += p.Stars
	}
	return total
}

func (s *SaveSlot) CompletedCount() int {
	total := 0
	for _, p := range s.Puzzles {
		if p.Completed {
			total++
		}
	}
	return total
}

func (s *SaveSlot) IsPuzzleCompleted(key string) bool {
	if s == nil || s.Puzzles == nil {
		return false
	}
	return s.Puzzles[key].Completed
}

func (s *SaveSlot) IsPuzzleUnlocked(index int, orderedKeys []string) bool {
	if index <= 0 {
		return true
	}
	if s == nil || index-1 >= len(orderedKeys) {
		return false
	}
	return s.IsPuzzleCompleted(orderedKeys[index-1])
}

func ActiveSave() *SaveSlot {
	if saveData.ActiveSlot < 0 || saveData.ActiveSlot >= NumSaveSlots {
		return nil
	}
	slot := &saveData.Slots[saveData.ActiveSlot]
	if !slot.Used {
		return nil
	}
	return slot
}

func SetActiveSave(slotIdx int) {
	if slotIdx < 0 || slotIdx >= NumSaveSlots {
		saveData.ActiveSlot = -1
		return
	}
	saveData.ActiveSlot = slotIdx
	saveData.Slots[slotIdx].LastPlayed = time.Now().Unix()
	SaveGameData()
}

func StartNewSave(slotIdx int, name string, difficulty Difficulty) {
	if slotIdx < 0 || slotIdx >= NumSaveSlots {
		return
	}
	if name == "" {
		name = "Save " + string(rune('1'+slotIdx))
	}
	if difficulty == "" {
		difficulty = DifficultyEasy
	}
	saveData.Slots[slotIdx] = SaveSlot{
		Used:       true,
		Name:       name,
		Difficulty: difficulty,
		LastPlayed: time.Now().Unix(),
		Puzzles:    make(map[string]PuzzleProgress),
	}
	saveData.ActiveSlot = slotIdx
	SaveGameData()
}

func DeleteSave(slotIdx int) {
	if slotIdx < 0 || slotIdx >= NumSaveSlots {
		return
	}
	saveData.Slots[slotIdx] = SaveSlot{}
	if saveData.ActiveSlot == slotIdx {
		saveData.ActiveSlot = -1
	}
	SaveGameData()
}

func RecordPuzzleComplete(puzzleKey string, score int32, stars int, elapsedSec int64, moves int) {
	slot := ActiveSave()
	if slot == nil || puzzleKey == "" {
		return
	}
	slot.ensureMap()
	prev := slot.Puzzles[puzzleKey]
	next := prev
	next.Completed = true
	if score > prev.BestScore {
		next.BestScore = score
	}
	if stars > prev.Stars {
		next.Stars = stars
	}
	if !prev.Completed || (elapsedSec > 0 && (prev.BestTime == 0 || elapsedSec < prev.BestTime)) {
		next.BestTime = elapsedSec
	}
	if !prev.Completed || (moves > 0 && (prev.BestMoves == 0 || moves < prev.BestMoves)) {
		next.BestMoves = moves
	}
	slot.Puzzles[puzzleKey] = next
	slot.LastPlayed = time.Now().Unix()
	SaveGameData()
}
