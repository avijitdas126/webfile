package logs



import (
	"io"
	"log"
	"os"
)

var (
	InfoLog    *log.Logger
	WarningLog *log.Logger
	ErrorLog   *log.Logger
)

func Init() {
	// 1. Open the log file
	logFile, err := os.OpenFile("app.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0666)
	if err != nil {
		log.Fatal(err)
	}

	// 2. Create a MultiWriter that writes to both the file and Stdout
	multiWriter := io.MultiWriter(os.Stdout, logFile)

	// 3. Initialize loggers using the MultiWriter
	flags := log.Ldate | log.Ltime | log.Lshortfile

	InfoLog = log.New(multiWriter, "INFO: ", flags)
	WarningLog = log.New(multiWriter, "WARNING: ", flags)
	ErrorLog = log.New(multiWriter, "ERROR: ", flags)
}