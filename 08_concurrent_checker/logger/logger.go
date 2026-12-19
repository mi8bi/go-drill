package logger

import (
	"fmt"
	"log"
	"os"
)

const (
	LevelInfo int = iota
	LevelWarn
	LevelError
	LevelFatal
)

var currentLevel = LevelInfo

func init() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
}

func SetLevel(level int) {
	currentLevel = level
}

func Info(msg string) {
	if currentLevel <= LevelInfo {
		log.Output(2, fmt.Sprintf("[INFO] %s", msg))
	}
}

func Infof(format string, a ...any) {
	if currentLevel <= LevelInfo {
		log.Output(2, fmt.Sprintf("[INFO] "+format, a...))
	}
}

func Warn(msg string) {
	if currentLevel <= LevelWarn {
		log.Output(2, fmt.Sprintf("[WARN] %s", msg))
	}
}

func Warnf(format string, a ...any) {
	if currentLevel <= LevelWarn {
		log.Output(2, fmt.Sprintf("[WARN] "+format, a...))
	}
}

func Error(msg string) {
	if currentLevel <= LevelError {
		log.Output(2, fmt.Sprintf("[Error] %s", msg))
	}
}

func Errorf(format string, a ...any) {
	if currentLevel <= LevelError {
		log.Output(2, fmt.Sprintf("[Error] "+format, a...))
	}
}

func Fatal(msg string) {
	if currentLevel <= LevelFatal {
		log.Output(2, fmt.Sprintf("[Fatal] %s", msg))
		os.Exit(1)
	}
}

func Fatalf(format string, a ...any) {
	if currentLevel <= LevelFatal {
		log.Output(2, fmt.Sprintf("[Fatal] "+format, a...))
		os.Exit(1)
	}
}
