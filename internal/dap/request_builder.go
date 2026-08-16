package dap

import (
	"encoding/json"
	"strconv"
	"strings"
)

type RequestBuilder struct {
	builder strings.Builder
}

func NewDapRequestBuilder() RequestBuilder {
	return RequestBuilder{
		builder: strings.Builder{},
	}
}

func (rb RequestBuilder) BuildRequest(request Request) []byte {
	data, err := json.Marshal(request)
	if err != nil {
		panic("Failed to marshal request to JSON")
	}

	return rb.createDapRequest(string(data))
}

func (rb RequestBuilder) createDapRequest(jsonString string) []byte {
	rb.builder.Reset()
	rb.builder.WriteString("Content-Length: ")
	rb.builder.WriteString(strconv.Itoa(len(jsonString)))
	rb.builder.WriteString("\r\n\r\n")
	rb.builder.WriteString(jsonString)
	return []byte(rb.builder.String())
}
