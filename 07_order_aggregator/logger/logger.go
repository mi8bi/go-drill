package logger

import "log"

const (
	LevelInfo  = 1
	LevelWarn  = 2
	LevelError = 3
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
		log.Printf("[INFO] %s", msg)
	}
}

func Warn(msg string) {
	if currentLevel <= LevelWarn {
		log.Printf("[WARN] %s", msg)
	}
}

func Error(msg string) {
	if currentLevel <= LevelError {
		log.Fatalf("[ERROR] %s", msg)
	}
}
