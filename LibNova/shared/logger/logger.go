package logger

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
)

// New creates a structured JSON logger for a service.
// Logs are written to both the console and the specified log file.
func New(serviceName string, logFile string) (*slog.Logger, func() error, error) {
	// Check that the service name is provided.
	if serviceName == "" {
		return nil, nil, fmt.Errorf("service name is required")
	}

	// Check that the log file path is provided.
	if logFile == "" {
		return nil, nil, fmt.Errorf("log file path is required")
	}

	// Create the log directory if it does not exist.
	logDirectory := filepath.Dir(logFile)

	if err := os.MkdirAll(logDirectory, 0755); err != nil {
		return nil, nil, fmt.Errorf("failed to create log directory: %w", err)
	}

	// Open the log file in append mode.
	file, err := os.OpenFile(
		logFile,
		os.O_CREATE|os.O_APPEND|os.O_WRONLY,
		0644,
	)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to open log file: %w", err)
	}

	// Send every log entry to both the console and the log file.
	multiWriter := io.MultiWriter(os.Stdout, file)

	// Create a JSON structured logging handler.
	handler := slog.NewJSONHandler(multiWriter, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})

	// Attach the service name to every log entry.
	serviceLogger := slog.New(handler).With(
		slog.String("service", serviceName),
	)

	// Return a function to close the log file safely.
	closeFile := func() error {
		return file.Close()
	}

	return serviceLogger, closeFile, nil
}
