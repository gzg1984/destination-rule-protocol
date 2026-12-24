package destinationrules

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestImageTransformJSONShape(t *testing.T) {
	want := ImageTransform{
		Crop: &ImageCropOptions{
			Mode: ImageCropModeRectangle, X: 11, Y: 7, Width: 320, Height: 180,
		},
	}

	raw, err := json.Marshal(want)
	if err != nil {
		t.Fatalf("marshal image transform: %v", err)
	}
	const expected = `{"crop":{"mode":"rectangle","x":11,"y":7,"width":320,"height":180}}`
	if string(raw) != expected {
		t.Fatalf("image transform JSON = %s, want %s", raw, expected)
	}
	var got ImageTransform
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("unmarshal image transform: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("round-tripped image transform = %#v, want %#v", got, want)
	}
}

func TestDuplicateFilesJSONShape(t *testing.T) {
	want := DuplicateFiles{KeepPath: "/movies/Film/Film.mkv", DeletePath: "/movies/Film/Film-copy.mkv"}
	raw, err := json.Marshal(want)
	if err != nil {
		t.Fatalf("marshal duplicate file paths: %v", err)
	}
	const expected = `{"keep_path":"/movies/Film/Film.mkv","delete_path":"/movies/Film/Film-copy.mkv"}`
	if string(raw) != expected {
		t.Fatalf("duplicate file JSON = %s, want %s", raw, expected)
	}
	var got DuplicateFiles
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("unmarshal duplicate file paths: %v", err)
	}
	if got != want {
		t.Fatalf("round-tripped duplicate file paths = %#v, want %#v", got, want)
	}
}
