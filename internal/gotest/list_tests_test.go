package gotest

import (
	"reflect"
	"testing"

	"github.com/otaviog/run-ide/internal/unittest"
)

func TestParseTestListSkipsOtherOutput(t *testing.T) {
	got := parseTestList("Testing the setup\nTesting\nTestA\r\nTest_b\nExample\nFuzzÉ\nBenchmarkX\nTestC: log line\n\nTest1")
	want := []unittest.TestCase{
		{Name: "TestA"}, {Name: "Test_b"}, {Name: "Example"}, {Name: "FuzzÉ"}, {Name: "Test1"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("parseTestList() = %+v, want %+v", got, want)
	}
}
