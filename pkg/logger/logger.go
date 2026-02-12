package logger

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"runtime/debug"
	"strings"
	"time"
)

const (
	levelInfo  string = "INFO"
	levelError string = "ERROR"
	levelWarn  string = "WARN"
	levelDebug string = "DEBUG"
)

type logInterface interface {
	Info(msg string, data interface{})
	Error(msg string, data interface{}, err error)
	Warn(msg string, data interface{}, err error)
}

type logger struct {
	GlobalEventName string      `json:"global_event_name"`
	GlobalEventTime string      `json:"global_event_time"`
	ServiceName     string      `json:"service_name"`
	Environment     string      `json:"enviroment"`
	Level           string      `json:"level"`
	Message         string      `json:"message"`
	Context         interface{} `json:"context"`
	Error           interface{} `json:"error,omitempty"`
}

type traceError struct {
	Message string `json:"message"`
	Trace   string `json:"trace"`
}

type logSend struct {
	globalEventName string
}

func New(globalEventName string) logInterface {
	return &logSend{
		globalEventName: globalEventName,
	}
}

func (log *logSend) Info(msg string, data interface{}) {
	send(log.globalEventName, levelInfo, msg, data, nil)
}

func (log *logSend) Error(msg string, data interface{}, err error) {
	send(log.globalEventName, levelError, msg, data, err)
}

func (log *logSend) Warn(msg string, data interface{}, err error) {
	send(log.globalEventName, levelWarn, msg, data, err)
}

func send(eventName, level, msg string, data interface{}, err error) {

	logger := createLogger(eventName, level, msg, data, err)

	jsonData, _ := json.Marshal(logger)

	compactJson := new(bytes.Buffer)
	erro := json.Compact(compactJson, jsonData)
	if erro != nil {
		fmt.Println("Não foi possível compactar o JSON para logs:", erro.Error())
		return
	}

	fmt.Printf("\033[33m%s\033[0m\n", compactJson.String())
}

func createLogger(eventName string, level, msg string, data interface{}, err error) logger {

	var (
		traceError traceError
		logger     logger
	)

	if level == levelError && err != nil {
		traceError.Message = err.Error()
		traceError.Trace = getTrace()
	}

	if traceError.Trace != "" || traceError.Message != "" {
		logger.Error = traceError
	}

	now := time.Now().UTC()
	threeHoursAgo := now.Add(-3 * time.Hour)
	eventTime := threeHoursAgo.Format("2006-01-02T15:04:05")

	logger.GlobalEventName = eventName
	logger.GlobalEventTime = eventTime
	logger.ServiceName = os.Getenv("APP_NAME")
	logger.Environment = os.Getenv("APP_ENV")
	logger.Level = level
	logger.Message = msg
	logger.Context = data

	return logger
}

func getTrace() string {
	stackLines := strings.Split(string(debug.Stack()), "\n")
	var filteredLines []string

	lineRegex := regexp.MustCompile(`([a-zA-Z0-9_/\.]+):(\d+)`)

	excludePatterns := []*regexp.Regexp{

		regexp.MustCompile(`/runtime/debug/stack\.go`),
		regexp.MustCompile(`/pkg/logger/logger\.go`),
	}

LineLoop:
	for _, line := range stackLines {

		for _, pattern := range excludePatterns {
			if pattern.MatchString(line) {
				continue LineLoop
			}
		}

		if matches := lineRegex.FindStringSubmatch(line); len(matches) == 3 {
			filteredLines = append(filteredLines, fmt.Sprintf("%s:%s", matches[1], matches[2]))
		}
	}

	return strings.Join(filteredLines, "\n")
}
