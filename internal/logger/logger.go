package logger

import (
	"log"
	"os"
)

var (
	// Logger is the instance of the logger
	Logger *log.Logger
)

func init() {
	file, err := os.OpenFile("app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatal(err)
	}

	Logger = log.New(file, "INFO: ", log.Ldate|log.Ltime|log.Lshortfile)
}

// Info logs informational messages
func Info(message string) {
	Logger.Println(message)
}

// Error logs error messages
func Error(message string) {
	Logger.Println("ERROR: " + message)
}
