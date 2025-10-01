package logger

import "log"

func Info(msg string) {
	log.Println("INFO:", msg)
}

func Error(msg string, err error) {
	log.Printf("[ALERT ERROR]: %s | %v", msg, err)
}
