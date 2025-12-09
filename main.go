package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"github.com/fatih/color"
	"io"
	"os"
	"strings"
)

func main() {
	readStream()
}

func readStream() {
	reader := bufio.NewReader(os.Stdin)

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				break
			}
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			break
		}

		log, err := parseLine([]byte(line))
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			continue
		}

		fmt.Println(log)
	}
}

func getLogLevelColor(logLevel string) *color.Color {
	switch logLevel {
	case "ERROR":
		return color.New(color.FgRed)
	case "INFO":
		return color.New(color.FgBlue)
	case "DEBUG":
		return color.New(color.FgYellow)
	default:
		return color.New(color.FgWhite)
	}
}

func parseLine(line []byte) (string, error) {
	data := &Log{}
	if err := json.Unmarshal(line, &data); err != nil {
		return "", err
	}

	logLevel := strings.ToUpper(data.Level)

	c := getLogLevelColor(logLevel)

	logLevel = c.Sprintf("[%s]", logLevel)

	return fmt.Sprintf(
		"%s %s: %s",
		logLevel,
		data.Timestamp,
		data.Message,
	), nil
}

type Log struct {
	Timestamp string `json:"timestamp"`
	Level     string `json:"level"`
	Message   string `json:"msg"`
}
