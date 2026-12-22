package saves

import (
	"testing"

	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/common"
)

func TestNewGameDialogOpenAndClose(t *testing.T) {
	d := &newGameDialog{}
	d.Open(2)

	if !d.open || d.slotIdx != 2 {
		t.Fatalf("expected open=true slotIdx=2, got open=%v slotIdx=%d", d.open, d.slotIdx)
	}
	if d.name != "Slot 3" {
		t.Fatalf("expected default name 'Slot 3', got %q", d.name)
	}
	if d.difficulty != common.DifficultyEasy {
		t.Fatalf("expected default difficulty Easy, got %v", d.difficulty)
	}
	if d.confirmed || d.cancelled {
		t.Fatalf("expected confirmed=false cancelled=false on Open")
	}

	d.Close()
	if d.open {
		t.Fatal("expected open=false after Close")
	}
}
