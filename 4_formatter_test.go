package go_logging

import (
	"github.com/sirupsen/logrus"
	"testing"
)

func TestFormatter(t *testing.T) {
	logger := logrus.New()

	// Mengubah format output ke json
	logger.SetFormatter(&logrus.JSONFormatter{})
	logger.Info("Hello Info")
	logger.Error("Hello Error")
}
