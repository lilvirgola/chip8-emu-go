package rom

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadROMValidation(t *testing.T) {
	dir := t.TempDir()

	if _, err := Load(filepath.Join(dir, "missing.ch8"), 4096); err == nil {
		t.Fatal("expected error for missing ROM")
	}

	emptyPath := filepath.Join(dir, "empty.ch8")
	if err := os.WriteFile(emptyPath, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(emptyPath, 4096); err == nil {
		t.Fatal("expected error for empty ROM")
	}

	bigPath := filepath.Join(dir, "big.ch8")
	if err := os.WriteFile(bigPath, make([]byte, 4096-0x200+1), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(bigPath, 4096); err == nil {
		t.Fatal("expected error for oversized ROM")
	}

	validPath := filepath.Join(dir, "valid.ch8")
	want := []byte{0x00, 0xE0, 0x12, 0x00}
	if err := os.WriteFile(validPath, want, 0o600); err != nil {
		t.Fatal(err)
	}
	r, err := Load(validPath, 4096)
	if err != nil {
		t.Fatalf("unexpected error loading valid ROM: %v", err)
	}
	if len(r.Data) != len(want) {
		t.Fatalf("got %d bytes, want %d", len(r.Data), len(want))
	}
}

