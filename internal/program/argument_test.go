package program

import (
	"reflect"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestArgumentUnmarshalYAML(t *testing.T) {
	const document = `
video/someScene: {type: file, default: [a, b], description: d}
image/SomeKind/ExtractKind/image.png: {type: int, default: 3}
`
	var got map[string]Argument
	if err := yaml.Unmarshal([]byte(document), &got); err != nil {
		t.Fatalf("Expected no error, but got: %v", err)
	}
	want := map[string]Argument{
		"video/someScene":                      {Type: File, DefaultValues: ArgumentDefaults{"a", "b"}, Description: "d"},
		"image/SomeKind/ExtractKind/image.png": {Type: Int, DefaultValues: ArgumentDefaults{"3"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}

	if err := yaml.Unmarshal([]byte("x: {type: nope}"), &got); err == nil {
		t.Error("Expected an error for an unknown type, but got nil")
	}
}
