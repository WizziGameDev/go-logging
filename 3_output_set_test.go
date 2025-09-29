package go_logging

import (
	"github.com/sirupsen/logrus"
	"os"
	"testing"
)

/*
	Dari console ke file
*/

func TestOutputLog(t *testing.T) {
	logger := logrus.New()

	file, _ := os.OpenFile("test.log", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0666)
	logger.SetOutput(file)
	logger.SetLevel(logrus.DebugLevel)

	logger.Trace("Hello Trace")
	logger.Debug("Hello Debug")
	logger.Info("Hello Info")
}
