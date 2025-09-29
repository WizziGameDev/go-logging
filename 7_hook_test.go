package go_logging

import (
	"fmt"
	"github.com/sirupsen/logrus"
	"testing"
)

/*
	Ketika ada error tertentu ke trigger function tertentu akan di eksekusi dan bisa dilakukan
	seperti pengiriman message ke programmer atau hal lainnya

	Akan ketrigger sebelum kejadian, bukan setelah kejadian
*/

type SampleHook struct {
}

// Ini syarat level agar function fire ketrigger
func (s *SampleHook) Levels() []logrus.Level {
	return []logrus.Level{logrus.ErrorLevel, logrus.WarnLevel}
}

func (s *SampleHook) Fire(entry *logrus.Entry) error {
	// bisa kirim lewat email
	fmt.Println("Sample Hook Fire, kirim ke programmer", entry.Level.String(), entry.Message)
	return nil
}

func TestHook(t *testing.T) {
	logger := logrus.New()
	logger.AddHook(&SampleHook{})

	logger.Warn("Hello mau trigger hook")
}
