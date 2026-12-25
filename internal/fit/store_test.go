package fit

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestSaveAndLoad(t *testing.T) {
	state := t.TempDir()
	if _, err := Load(state, "a-job"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing: %v", err)
	}
	r := Evaluate("a-job", "2026-12-25", musts(1, 0, 0, 0), corpus(t))
	for range 2 { // a second save replaces the first
		if err := Save(state, r); err != nil {
			t.Fatal(err)
		}
	}
	got, err := Load(state, "a-job")
	if err != nil || !reflect.DeepEqual(got, r) {
		t.Fatalf("%v: %+v", err, got)
	}
	files, _ := os.ReadDir(filepath.Join(state, Dir))
	if len(files) != 1 {
		t.Errorf("files left: %v", files)
	}
	if err := os.WriteFile(path(state, "a-job"), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(state, "a-job"); !errors.Is(err, ErrMalformed) {
		t.Errorf("corrupt: %v", err)
	}
}
