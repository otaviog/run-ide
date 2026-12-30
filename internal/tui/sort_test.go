package tui

import (
	"reflect"
	"testing"

	"github.com/otaviog/run-ide/internal/unittest"
)

func TestSortedNames(t *testing.T) {
	names := []string{"vet", "Build", "app"}
	if got, want := sortedNames(names), []string{"app", "Build", "vet"}; !reflect.DeepEqual(got, want) {
		t.Errorf("sortedNames() = %q, want %q", got, want)
	}
	if names[0] != "vet" {
		t.Error("Expected the input to be left alone")
	}
}

func TestSortedCasesByTag(t *testing.T) {
	cases := []unittest.TestCase{
		{Name: "b untagged"},
		{Name: "z", Tags: []string{"video"}},
		{Name: "a untagged"},
		{Name: "b", Tags: []string{"Audio"}},
		{Name: "a", Tags: []string{"audio", "slow"}},
		{Name: "a", Tags: []string{"audio"}},
	}

	got := []string{}
	for _, testCase := range sortedCases(cases) {
		got = append(got, testCase.Name+formatTags(testCase.Tags))
	}
	want := []string{"a[audio]", "b[Audio]", "a[audio][slow]", "z[video]", "a untagged[]", "b untagged[]"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("sortedCases() = %q, want %q", got, want)
	}
}

func TestSortedCasesWithoutTags(t *testing.T) {
	got := sortedCases([]unittest.TestCase{{Name: "vector"}, {Name: "Array"}, {Name: "map"}})
	want := []unittest.TestCase{{Name: "Array"}, {Name: "map"}, {Name: "vector"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("sortedCases() = %v, want %v", got, want)
	}
}
