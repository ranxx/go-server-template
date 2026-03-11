package log

import (
	"io"
	"os"
	"runtime"
	"strconv"

	"github.com/ranxx/go-server-template/config"
	"github.com/sirupsen/logrus"
)

var log = logrus.New()

// Init init
func Init() {
	log.SetFormatter(&logrus.JSONFormatter{
		TimestampFormat: "2006-01-02 15:04:05", //时间格式
		CallerPrettyfier: func(f *runtime.Frame) (function string, file string) {
			return "", f.File + ":" + strconv.Itoa(f.Line)
		},
	})
	log.SetReportCaller(true)
	log.SetOutput(NewWriter())
}

// Logrus logrus
func Logrus() *logrus.Logger {
	return log
}

// Writer writer
type Writer struct {
	File io.Writer
}

// NewWriter new writer
func NewWriter() *Writer {
	return &Writer{
		File: config.GetLogio(),
	}
}

// WriteString write string
func (w *Writer) WriteString(s string) (n int, err error) {
	if w.File == nil || w.File == os.Stdout { // 防止写两个日志
		return w.File.Write([]byte(s))
	}
	w.File.Write([]byte(s))
	return os.Stdout.WriteString(s)
}

// Write write
func (w *Writer) Write(b []byte) (n int, err error) {
	if w.File == nil || w.File == os.Stdout { // 防止写两个日志
		return w.File.Write(b)
	}
	w.File.Write(b)
	return os.Stdout.Write(b)
}
