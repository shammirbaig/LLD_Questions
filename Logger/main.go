package main

import (
	"fmt"
	"os"
	"sync"
	"time"
)

///////////////////////////////////////////////////////////////
/////////////////////// DESIGN OVERVIEW ///////////////////////
///////////////////////////////////////////////////////////////

/*
LOGGER LLD DESIGN (INTERVIEW READY)

We are designing a logging system that:

1. Supports multiple log levels (DEBUG, INFO, WARN, ERROR, FATAL)
2. Supports multiple output destinations (console, file, etc.)
3. Is thread-safe
4. Is non-blocking (asynchronous logging)
5. Is extensible (Open/Closed Principle)
6. Supports pluggable formatting (Strategy Pattern)

--------------------------------------------------------------
DESIGN PATTERNS USED:

1. Strategy Pattern:
   - Formatter interface
   - LogWriter interface
   This allows us to change formatting or writing behavior
   without modifying Logger core logic.

2. Composition over Inheritance:
   Logger "has" writers and formatter.

3. Dependency Inversion Principle:
   Logger depends on abstractions (Formatter, LogWriter),
   not concrete implementations.

4. Asynchronous Processing:
   Uses buffered channel + background goroutine
   to avoid blocking application threads.

--------------------------------------------------------------
FLOW:

Application → Logger.Log() → channel → background worker
→ format → write to all writers

--------------------------------------------------------------
*/

///////////////////////////////////////////////////////////////
/////////////////////// LOG LEVEL /////////////////////////////
///////////////////////////////////////////////////////////////

/*
LogLevel defines severity of log message.
Using int for fast comparison.

Higher value = higher severity
*/
type LogLevel int

const (
	DEBUG LogLevel = iota
	INFO
	WARN
	ERROR
	FATAL
)

/*
String method helps convert log level to readable string.
Used during formatting.
*/
func (l LogLevel) String() string {
	switch l {
	case DEBUG:
		return "DEBUG"
	case INFO:
		return "INFO"
	case WARN:
		return "WARN"
	case ERROR:
		return "ERROR"
	case FATAL:
		return "FATAL"
	default:
		return "UNKNOWN"
	}
}

///////////////////////////////////////////////////////////////
/////////////////////// LOG ENTRY /////////////////////////////
///////////////////////////////////////////////////////////////

/*
LogEntry represents a single log event.

Encapsulating all data in a struct makes system extensible.
Later we can add:
- RequestID
- TraceID
- Structured fields (map[string]interface{})
*/
type LogEntry struct {
	Level   LogLevel
	Message string
	Time    time.Time
}

///////////////////////////////////////////////////////////////
/////////////////////// FORMATTER /////////////////////////////
///////////////////////////////////////////////////////////////

/*
Formatter is a Strategy interface.

Why?
We may want:
- Plain text format
- JSON format
- Custom format

Instead of modifying Logger, we plug a new Formatter.
*/
type Formatter interface {
	Format(entry LogEntry) string
}

/*
TextFormatter implements simple human-readable logging.
*/
type TextFormatter struct{}

/*
Format converts LogEntry into formatted string.
*/
func (f *TextFormatter) Format(entry LogEntry) string {
	return fmt.Sprintf(
		"%s [%s] %s\n",
		entry.Time.Format(time.RFC3339),
		entry.Level.String(),
		entry.Message,
	)
}

///////////////////////////////////////////////////////////////
/////////////////////// WRITER ////////////////////////////////
///////////////////////////////////////////////////////////////

/*
LogWriter is another Strategy interface.

Why?
We may want:
- Console output
- File output
- Kafka writer
- HTTP writer
- Database writer

Logger does NOT care where logs go.
It just calls Write().
*/
type LogWriter interface {
	Write(message string) error
}

///////////////////////////////////////////////////////////////
/////////////////////// CONSOLE WRITER ////////////////////////
///////////////////////////////////////////////////////////////

/*
ConsoleWriter writes logs to stdout.
*/
type ConsoleWriter struct{}

/*
Write prints message to console.
*/
func (c *ConsoleWriter) Write(message string) error {
	_, err := fmt.Print(message)
	return err
}

///////////////////////////////////////////////////////////////
/////////////////////// FILE WRITER ///////////////////////////
///////////////////////////////////////////////////////////////

/*
FileWriter writes logs to file.

Mutex is required because:
Multiple goroutines may write simultaneously.
File writes must be thread-safe.
*/
type FileWriter struct {
	file *os.File
	mu   sync.Mutex
}

/*
Factory function to create FileWriter.

Encapsulates file opening logic.
*/
func NewFileWriter(path string) (*FileWriter, error) {
	file, err := os.OpenFile(
		path,
		os.O_APPEND|os.O_CREATE|os.O_WRONLY,
		0644,
	)
	if err != nil {
		return nil, err
	}

	return &FileWriter{
		file: file,
	}, nil
}

/*
Write safely writes to file using mutex.
*/
func (f *FileWriter) Write(message string) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	_, err := f.file.WriteString(message)
	return err
}

///////////////////////////////////////////////////////////////
/////////////////////// LOGGER CORE ///////////////////////////
///////////////////////////////////////////////////////////////

/*
Logger is the main orchestrator.

It contains:
- log level (minimum severity)
- formatter
- multiple writers
- buffered channel for async logging
- waitgroup for graceful shutdown
*/
type Logger struct {
	level     LogLevel
	formatter Formatter
	writers   []LogWriter

	logChan chan LogEntry
	wg      sync.WaitGroup
}

/*
NewLogger acts as a factory.

It:
1. Initializes buffered channel
2. Starts background worker
*/
func NewLogger(level LogLevel, formatter Formatter, writers ...LogWriter) *Logger {
	logger := &Logger{
		level:     level,
		formatter: formatter,
		writers:   writers,
		logChan:   make(chan LogEntry, 100), // buffered for async
	}

	// Start background processor
	logger.wg.Add(1)
	go logger.processLogs()

	return logger
}

/*
processLogs runs in background goroutine.

Why separate goroutine?
To make logging non-blocking for application threads.

It:
1. Reads from channel
2. Filters by level
3. Formats
4. Writes to all writers
*/
func (l *Logger) processLogs() {
	defer l.wg.Done()

	for entry := range l.logChan {

		// Skip logs below configured level
		if entry.Level < l.level {
			continue
		}

		// Format once
		formatted := l.formatter.Format(entry)

		// Write to all writers
		for _, writer := range l.writers {
			_ = writer.Write(formatted)
		}
	}
}

/*
Log is the generic logging function.

Creates LogEntry and pushes to channel.

Non-blocking unless channel is full.
*/
func (l *Logger) Log(level LogLevel, message string) {
	entry := LogEntry{
		Level:   level,
		Message: message,
		Time:    time.Now(),
	}

	l.logChan <- entry
}

/*
Convenience methods improve usability.
*/
func (l *Logger) Debug(msg string) { l.Log(DEBUG, msg) }
func (l *Logger) Info(msg string)  { l.Log(INFO, msg) }
func (l *Logger) Warn(msg string)  { l.Log(WARN, msg) }
func (l *Logger) Error(msg string) { l.Log(ERROR, msg) }

/*
Close ensures graceful shutdown.

Important in production:
- Flush remaining logs
- Avoid data loss
*/
func (l *Logger) Close() {
	close(l.logChan)
	l.wg.Wait()
}

///////////////////////////////////////////////////////////////
/////////////////////// MAIN FUNCTION /////////////////////////
///////////////////////////////////////////////////////////////

/*
Demonstration of usage.

In real-world applications:
- Logger may be singleton
- Logger may be injected using DI
*/
func main() {

	console := &ConsoleWriter{}

	fileWriter, err := NewFileWriter("app.log")
	if err != nil {
		fmt.Println("Error creating file writer:", err)
		return
	}

	logger := NewLogger(
		INFO,             // minimum level
		&TextFormatter{}, // strategy
		console,
		fileWriter,
	)

	logger.Info("Application started")
	logger.Debug("This will not appear (below INFO)")
	logger.Warn("This is a warning")
	logger.Error("Something failed")

	logger.Close()
}
