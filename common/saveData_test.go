package common

import (
	"path/filepath"
	"testing"
)

func setupTestSaveData(t *testing.T) {
	t.Helper()
	origData := saveData
	origPath := savesPath
	saveData = &SaveData{ActiveSlot: -1}
	savesPath = filepath.Join(t.TempDir(), "saves.json")
	t.Cleanup(func() {
		saveData = origData
		savesPath = origPath
	})
}

func TestSaveDataSlotLifecycleAndStats(t *testing.T) {
	setupTestSaveData(t)

	if ActiveSave() != nil {
		t.Fatal("expected nil ActiveSave initially")
	}

	StartNewSave(0, "", "")
	slot := ActiveSave()
	if slot == nil {
		t.Fatal("expected non-nil ActiveSave after StartNewSave")
	}
	if slot.Name != "Save 1" || slot.Difficulty != DifficultyEasy || !slot.Used {
		t.Fatalf("unexpected default slot state: %+v", slot)
	}

	keys := []string{"p1", "p2", "p3"}
	if !slot.IsPuzzleUnlocked(0, keys) {
		t.Fatal("first puzzle should always be unlocked")
	}
	if slot.IsPuzzleUnlocked(1, keys) {
		t.Fatal("second puzzle should be locked before first completes")
	}

	RecordPuzzleComplete("p1", 1000, 2, 120, 45)
	if !slot.IsPuzzleCompleted("p1") || !slot.IsPuzzleUnlocked(1, keys) {
		t.Fatal("expected p1 completed and p2 unlocked")
	}

	// Worse score/stars/time/moves should not overwrite existing bests.
	RecordPuzzleComplete("p1", 800, 1, 200, 60)
	prog := slot.Puzzles["p1"]
	if prog.BestScore != 1000 || prog.Stars != 2 || prog.BestTime != 120 || prog.BestMoves != 45 {
		t.Fatalf("worse completion overwrote bests: %+v", prog)
	}

	// Better values should update bests.
	RecordPuzzleComplete("p1", 1500, 3, 95, 40)
	prog = slot.Puzzles["p1"]
	if prog.BestScore != 1500 || prog.Stars != 3 || prog.BestTime != 95 || prog.BestMoves != 40 {
		t.Fatalf("better completion did not update bests: %+v", prog)
	}

	RecordPuzzleComplete("p2", 500, 1, 80, 30)
	if slot.TotalPoints() != 2000 || slot.TotalStars() != 4 || slot.CompletedCount() != 2 {
		t.Fatalf("unexpected totals: pts=%d stars=%d completed=%d", slot.TotalPoints(), slot.TotalStars(), slot.CompletedCount())
	}

	StartNewSave(1, "Slot Two", DifficultyHard)
	if saveData.ActiveSlot != 1 {
		t.Fatalf("expected ActiveSlot=1, got %d", saveData.ActiveSlot)
	}

	SetActiveSave(0)
	if saveData.ActiveSlot != 0 {
		t.Fatalf("expected ActiveSlot=0, got %d", saveData.ActiveSlot)
	}

	DeleteSave(0)
	if saveData.ActiveSlot != -1 || saveData.Slots[0].Used {
		t.Fatalf("expected slot 0 deleted and ActiveSlot=-1, got active=%d used=%v", saveData.ActiveSlot, saveData.Slots[0].Used)
	}
}
