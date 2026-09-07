package catch2

import (
	"reflect"
	"testing"
)

const sampleOutput = `All available test cases:
  vector capacity grows
      [vector][growth]
  plain test with no tags
  factorial of 0 is 1
      [math]
3 matching test cases
`

func TestParseTestListNames(t *testing.T) {
	cases, err := ParseTestList(sampleOutput)
	if err != nil {
		t.Fatalf("Expected no error, but got: %v", err)
	}
	want := []string{"vector capacity grows", "plain test with no tags", "factorial of 0 is 1"}
	got := make([]string, 0, len(cases))
	for _, testCase := range cases {
		got = append(got, testCase.Name)
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("Expected names %v, but got: %v", want, got)
	}
}

func TestParseTestListTags(t *testing.T) {
	cases, err := ParseTestList(sampleOutput)
	if err != nil {
		t.Fatalf("Expected no error, but got: %v", err)
	}
	if len(cases) != 3 {
		t.Fatalf("Expected 3 test cases, but got: %d", len(cases))
	}

	if !reflect.DeepEqual(cases[0].Tags, []string{"vector", "growth"}) {
		t.Errorf("Expected [vector growth], but got: %v", cases[0].Tags)
	}
	if len(cases[1].Tags) != 0 {
		t.Errorf("Expected no tags on the untagged case, but got: %v", cases[1].Tags)
	}
	if !reflect.DeepEqual(cases[2].Tags, []string{"math"}) {
		t.Errorf("Expected [math], but got: %v", cases[2].Tags)
	}
}

// TestParseTestListEmpty checks the no-tests case. A Catch2 binary with no
// tests prints only the trailer.
func TestParseTestListEmpty(t *testing.T) {
	cases, err := ParseTestList("0 matching test cases\n")
	if err != nil {
		t.Fatalf("Expected no error, but got: %v", err)
	}
	if len(cases) != 0 {
		t.Errorf("Expected no test cases, but got: %v", cases)
	}
}

// TestParseTestListNoTrailingNewline checks that the last test is not dropped
// when the output does not end in a newline.
func TestParseTestListNoTrailingNewline(t *testing.T) {
	cases, err := ParseTestList("All available test cases:\n  only test\n1 matching test case")
	if err != nil {
		t.Fatalf("Expected no error, but got: %v", err)
	}
	if len(cases) != 1 || cases[0].Name != "only test" {
		t.Errorf("Expected one case named 'only test', but got: %+v", cases)
	}
}
