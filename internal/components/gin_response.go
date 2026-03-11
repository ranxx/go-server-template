package components

import (
	"bytes"
	"io"

	"github.com/gin-gonic/gin"
)

// ResponseWriter response writer
type ResponseWriter struct {
	gin.ResponseWriter
	Buffer bytes.Buffer
	size   int
	status int
}

// WriteHeader write header
func (w *ResponseWriter) WriteHeader(code int) {
	w.status = code
}

// WriteHeaderNow write header now
func (w *ResponseWriter) WriteHeaderNow() {
	w.size = 0
	w.ResponseWriter.WriteHeader(w.status)
}

// Write write
func (w *ResponseWriter) Write(data []byte) (n int, err error) {
	w.WriteHeaderNow()
	n, err = w.ResponseWriter.Write(data)
	w.size += n

	w.Buffer.Write(data)
	return
}

// WriteString write string
func (w *ResponseWriter) WriteString(s string) (n int, err error) {
	w.WriteHeaderNow()
	n, err = io.WriteString(w.ResponseWriter, s)
	w.size += n

	w.Buffer.WriteString(s)
	return
}

// Status status
func (w *ResponseWriter) Status() int {
	return w.status
}

// Size size
func (w *ResponseWriter) Size() int {
	return w.size
}

// Written written
func (w *ResponseWriter) Written() bool {
	return w.size > 0
}
