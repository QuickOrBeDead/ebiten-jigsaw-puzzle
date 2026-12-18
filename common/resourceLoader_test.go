package common

import (
	"testing"
	"testing/fstest"
)

func TestResourceLoaderLoadBytesAndJSON(t *testing.T) {
	fsys := fstest.MapFS{
		"data/hello.txt": &fstest.MapFile{Data: []byte("world")},
		"data/item.json": &fstest.MapFile{Data: []byte(`{"name":"puzzle","count":42}`)},
	}

	loader := NewResourceLoader(fsys)

	raw, err := loader.LoadBytes("data/hello.txt")
	if err != nil {
		t.Fatalf("LoadBytes unexpected error: %v", err)
	}
	if string(raw) != "world" {
		t.Fatalf("LoadBytes got %q, want %q", string(raw), "world")
	}

	var parsed struct {
		Name  string `json:"name"`
		Count int    `json:"count"`
	}
	if err := loader.LoadJSON("data/item.json", &parsed); err != nil {
		t.Fatalf("LoadJSON unexpected error: %v", err)
	}
	if parsed.Name != "puzzle" || parsed.Count != 42 {
		t.Fatalf("LoadJSON got %+v, want {Name:puzzle Count:42}", parsed)
	}

	if _, err := loader.LoadBytes("data/missing.txt"); err == nil {
		t.Fatal("LoadBytes expected error for missing file, got nil")
	}
	if err := loader.LoadJSON("data/missing.json", &parsed); err == nil {
		t.Fatal("LoadJSON expected error for missing file, got nil")
	}
}
