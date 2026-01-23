package logger

import (
	"log/slog"
	"os"
)

var Log *slog.Logger

func Init(level string) {
	Log = slog.New(slog.NewJSONHandler(os.Stdout, nil))
}
