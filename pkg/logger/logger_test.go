package logger

import (
	"bytes"
	"errors"
	"io"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func captureOutput(f func()) string {
	r, w, _ := os.Pipe()
	old := os.Stdout
	os.Stdout = w
	f()
	w.Close()
	var buf bytes.Buffer
	io.Copy(&buf, r)
	os.Stdout = old
	return buf.String()
}

func TestInfo(t *testing.T) {
	log := New("test_event")
	output := captureOutput(func() {
		log.Info("Test message", map[string]string{"key": "value"})
	})

	assert.Contains(t, output, "\"level\":\"INFO\"")
	assert.Contains(t, output, "\"message\":\"Test message\"")
}

func TestWarn(t *testing.T) {
	log := New("test_event")
	output := captureOutput(func() {
		log.Warn("Warning message", nil, nil)
	})

	assert.Contains(t, output, "\"level\":\"WARN\"")
	assert.Contains(t, output, "\"message\":\"Warning message\"")
}

func TestError(t *testing.T) {
	log := New("test_event")
	err := errors.New("test error")
	output := captureOutput(func() {
		log.Error("Error occurred", nil, err)
	})

	assert.Contains(t, output, "\"level\":\"ERROR\"")
	assert.Contains(t, output, "\"message\":\"Error occurred\"")
	assert.Contains(t, output, "\"message\":\"test error\"")
}
