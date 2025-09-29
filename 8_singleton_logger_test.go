package go_logging

import (
	"github.com/sirupsen/logrus"
	"testing"
)

func TestSingleton(t *testing.T) {
	logrus.Info("Hello Info")
	logrus.Warn("Hello Warn")

	// Mulai ini dan seterusnya akan menggunakan format json
	logrus.SetFormatter(&logrus.JSONFormatter{})
	logrus.Info("Hello Info")
	logrus.Warn("Hello Warn")
}
