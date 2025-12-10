package main

import (
	"fmt"
	"os"
	"path"
	"strings"

	"github.com/sirupsen/logrus"
	prefixed "github.com/x-cray/logrus-prefixed-formatter"
)

func initLogging() (*os.File, error) {
	level, err := logrus.ParseLevel("debug")
	if err != nil {
		logrus.Errorf("parse log level: %v", err)
		return nil, nil
	}

	logrus.SetLevel(level)
	format := &prefixed.TextFormatter{
		ForceColors:      false,
		DisableColors:    false,
		ForceFormatting:  true,
		DisableTimestamp: false,
		DisableUppercase: false,
		FullTimestamp:    true,
		TimestampFormat:  "15:04:05.000",
		DisableSorting:   false,
		QuoteEmptyFields: false,
		QuoteCharacter:   "'",
		SpacePadding:     0,
		// Once:             sync.Once{},
	}
	logrus.SetFormatter(format)
	// dir := os.TempDir()
	file := path.Join("./", fmt.Sprintf("%s.log", strings.ToLower("aws-tools")))
	// file := path.Join(dir, fmt.Sprintf("%s.log", strings.ToLower("aws-tools")))
	fd, err := os.OpenFile(file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, os.FileMode(0760))
	if err != nil {
		return nil, fmt.Errorf("open log file: %v", err)
	}
	logrus.SetOutput(fd)
	return fd, nil
}
