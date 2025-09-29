package go_logging

import (
	"github.com/sirupsen/logrus"
	"testing"
)

func TestLogging(t *testing.T) {
	logger := logrus.New()

	logger.Println("Hello World")
}
