package go_logging

import (
	"github.com/sirupsen/logrus"
	"testing"
)

/*
	Menambahkan field tambahan untuk output, key = value
*/

func TestFieldLog(t *testing.T) {
	logger := logrus.New()

	logger.WithField("key", "value").Info("Hello Info")

	logger.WithField("key1", "value1").
		WithField("key2", "value2").
		Info("Hello Info1-2")

	// atau bisa lebih mudah jika lebih banyak lagi field nya
	logger.WithFields(logrus.Fields{
		"key0": "value0",
		"key1": "value1",
		"key2": "value2",
		"key3": "value3",
	})
}
