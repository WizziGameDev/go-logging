package go_logging

import (
	"github.com/sirupsen/logrus"
	"testing"
)

/*
	Dibelakang layar logrus di bungkus oleh entry dan log itu mengembalikan *entry
*/

func TestEntryLog(t *testing.T) {
	logger := logrus.New()

	entry := logrus.NewEntry(logger)
	entry.WithFields(logrus.Fields{
		"key0": "value0",
		"key1": "value1",
	}).Info("Hello Info")
}
