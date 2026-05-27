package utils

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"
)

var (
	infoLogger  *log.Logger
	errorLogger *log.Logger
)

func InitLogger(logDir string) error {
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return fmt.Errorf("failed to create log directory: %w", err)
	}

	logFile := filepath.Join(logDir, fmt.Sprintf("coverage_%s.log", time.Now().Format("20060102")))
	file, err := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("failed to open log file: %w", err)
	}

	infoLogger = log.New(file, "INFO: ", log.Ldate|log.Ltime|log.Lshortfile)
	errorLogger = log.New(file, "ERROR: ", log.Ldate|log.Ltime|log.Lshortfile)

	return nil
}

func Info(format string, v ...interface{}) {
	if infoLogger != nil {
		infoLogger.Printf(format, v...)
	}
	log.Printf("INFO: "+format, v...)
}

func Error(format string, v ...interface{}) {
	if errorLogger != nil {
		errorLogger.Printf(format, v...)
	}
	log.Printf("ERROR: "+format, v...)
}

func InfoWithFields(message string, fields map[string]interface{}) {
	if infoLogger != nil {
		infoLogger.Printf("%s %v", message, fields)
	}
	log.Printf("INFO: %s %v", message, fields)
}

func ErrorWithFields(message string, fields map[string]interface{}) {
	if errorLogger != nil {
		errorLogger.Printf("%s %v", message, fields)
	}
	log.Printf("ERROR: %s %v", message, fields)
}
