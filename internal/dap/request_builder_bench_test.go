package dap

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"testing"
)

// bigRequest mimics a launch request with a long argv, the case where payload
// size actually matters.
func bigRequest(argc int) Request {
	args := make([]string, argc)
	for i := range args {
		args[i] = "/some/reasonably/long/path/to/an/argument/number/" + strconv.Itoa(i)
	}

	return Request{
		Type:    TypeRequest,
		Command: "launch",
		Arguments: map[string]any{
			"program": "/usr/local/bin/target",
			"cwd":     "/home/user/workspace/project",
			"args":    args,
		},
	}
}

// buildWithStringsBuilder is the original shape: a strings.Builder held as a
// struct field, Reset on every call.
type stringsBuilderVariant struct {
	builder strings.Builder
}

func (v *stringsBuilderVariant) build(request Request) ([]byte, error) {
	data, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}

	v.builder.Reset()
	v.builder.WriteString("Content-Length: ")
	v.builder.WriteString(strconv.Itoa(len(data)))
	v.builder.WriteString("\r\n\r\n")
	v.builder.Write(data)
	return []byte(v.builder.String()), nil
}

// buildWithAppendf is the stateless variant.
func buildWithAppendf(request Request) ([]byte, error) {
	data, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}
	return fmt.Appendf(nil, "Content-Length: %d\r\n\r\n%s", len(data), data), nil
}

func benchSizes(b *testing.B, run func(b *testing.B, request Request)) {
	for _, argc := range []int{0, 100, 5000} {
		request := bigRequest(argc)
		b.Run(fmt.Sprintf("argc=%d", argc), func(b *testing.B) {
			b.ReportAllocs()
			run(b, request)
		})
	}
}

func BenchmarkStringsBuilder(b *testing.B) {
	benchSizes(b, func(b *testing.B, request Request) {
		var v stringsBuilderVariant
		for b.Loop() {
			if _, err := v.build(request); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func BenchmarkAppendf(b *testing.B) {
	benchSizes(b, func(b *testing.B, request Request) {
		for b.Loop() {
			if _, err := buildWithAppendf(request); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func BenchmarkRequestBuilder(b *testing.B) {
	benchSizes(b, func(b *testing.B, request Request) {
		var rb RequestBuilder
		for b.Loop() {
			if _, err := rb.BuildRequest(request); err != nil {
				b.Fatal(err)
			}
		}
	})
}
