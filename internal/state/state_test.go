package state

import "testing"

func TestSaveLoadRemove(t *testing.T) {
	DirOverride = t.TempDir()
	if _, ok, _ := Load(); ok {
		t.Fatal("expected no state initially")
	}
	want := State{UserColor: "#00FFFF", ClaudeColor: "#FFC107", PrevTheme: "dark"}
	if err := Save(want); err != nil {
		t.Fatalf("Save: %v", err)
	}
	got, ok, err := Load()
	if err != nil || !ok {
		t.Fatalf("Load: ok=%v err=%v", ok, err)
	}
	if got != want {
		t.Errorf("Load = %+v, want %+v", got, want)
	}
	if err := Remove(); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if _, ok, _ := Load(); ok {
		t.Fatal("expected no state after Remove")
	}
}
