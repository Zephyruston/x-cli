package output

import (
	"io"
	"os"
)

// Writer is an interface for output destinations
type Writer interface {
	WriteString(s string) (int, error)
	Write(p []byte) (int, error)
}

// FileWriter wraps a file output
type FileWriter struct {
	f *os.File
}

// NewFileWriter creates a writer for a file path
func NewFileWriter(path string) (*FileWriter, error) {
	f, err := os.Create(path)
	if err != nil {
		return nil, err
	}
	return &FileWriter{f: f}, nil
}

func (fw *FileWriter) WriteString(s string) (int, error) {
	return io.WriteString(fw.f, s)
}

func (fw *FileWriter) Write(p []byte) (int, error) {
	return fw.f.Write(p)
}

func (fw *FileWriter) Close() error {
	return fw.f.Close()
}

// StdoutWriter writes to os.Stdout
type StdoutWriter struct {
	w io.Writer
}

// NewStdoutWriter creates a stdout writer
func NewStdoutWriter() *StdoutWriter {
	return &StdoutWriter{w: os.Stdout}
}

func (sw *StdoutWriter) WriteString(s string) (int, error) {
	return io.WriteString(sw.w, s)
}

func (sw *StdoutWriter) Write(p []byte) (int, error) {
	return sw.w.Write(p)
}
