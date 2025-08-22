package logger

import (
	"fmt"
	"log"
	"os"
)

type Logger struct {
	infoLog  *log.Logger
	errorLog *log.Logger
}

const (
	infoLoggerPrefix  = "INFO "
	errorLoggerPrefix = "ERROR "
)

var logger Logger

func Init(filename string) error {
	file, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	logger = Logger{
		infoLog:  log.New(file, infoLoggerPrefix, log.Ldate|log.Ltime|log.Lshortfile),
		errorLog: log.New(file, errorLoggerPrefix, log.Ldate|log.Ltime|log.Lshortfile),
	}
	return nil
}

func Error(msg string) {
	msg = fmt.Sprintln("ERROR", msg)
	err := logger.errorLog.Output(2, msg)
	if err != nil {
		fmt.Println("logger log error:", err)
	}

}

func Info(msg string) {
	msg = fmt.Sprintln("INFO", msg)
	err := logger.infoLog.Output(2, msg)
	if err != nil {
		fmt.Println("logger log info error:", err)
	}

}
