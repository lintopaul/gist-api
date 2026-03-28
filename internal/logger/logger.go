package logger

import (
	"go.uber.org/zap"
)

// Log is package-level so handlers/services can emit structured logs.
// It starts as a no-op logger to keep tests and local usage safe
// even when Init() is not called.
var Log = zap.NewNop()

func Init() error {
	var err error
	Log, err = zap.NewProduction()
	return err
}

func Sync() {
	_ = Log.Sync()
}
