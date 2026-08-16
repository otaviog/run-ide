package dap

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
)

// RequestBuilder encodes requests onto the DAP wire format, reusing its buffers
// across calls so a long session does not reallocate per request.
//
// The zero value is ready to use. A RequestBuilder is not safe for concurrent
// use, and the slice returned by BuildRequest aliases an internal buffer: write
// it out before building the next request.
type RequestBuilder struct {
	body bytes.Buffer
	out  []byte
}

func NewDapRequestBuilder() RequestBuilder {
	return RequestBuilder{}
}

// BuildRequest encodes request as a DAP wire message: the JSON body prefixed by
// its Content-Length header.
func (rb *RequestBuilder) BuildRequest(request Request) ([]byte, error) {
	// Reset keeps the underlying array, unlike strings.Builder.Reset which
	// drops it: that is what makes the buffers worth holding onto.
	rb.body.Reset()
	if err := json.NewEncoder(&rb.body).Encode(request); err != nil {
		return nil, fmt.Errorf("marshal %s request: %w", request.Command, err)
	}

	// Encoder.Encode terminates the value with a newline that is not part of
	// the message body and must not be counted in Content-Length.
	body := bytes.TrimSuffix(rb.body.Bytes(), []byte("\n"))

	rb.out = rb.out[:0]
	rb.out = append(rb.out, "Content-Length: "...)
	rb.out = strconv.AppendInt(rb.out, int64(len(body)), 10)
	rb.out = append(rb.out, "\r\n\r\n"...)
	rb.out = append(rb.out, body...)

	return rb.out, nil
}
