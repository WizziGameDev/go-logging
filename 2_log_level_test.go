package go_logging

import (
	"github.com/sirupsen/logrus"
	"testing"
)

func TestLogLevel(t *testing.T) {
	// Default start dari info
	logger := logrus.New()

	// start log jadi level debug
	logger.SetLevel(logrus.DebugLevel)

	logger.Trace("Hello Trace")
	logger.Debug("Hello Debug")
	logger.Info("Hello Info")
	logger.Warn("Hello Warn")
	logger.Error("Hello Error")
}
