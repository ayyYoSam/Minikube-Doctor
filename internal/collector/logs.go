package collector

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

var (
	ErrLogsDirectoryNotFound = errors.New("minikube logs directory not found")
	ErrLogFileNotFound       = errors.New("minikube log file not found")
)

const minikubeLogPrefix = "minikube_"

// LogFile contains metadata about a Minikube post-mortem log.
type LogFile struct {
	Path       string
	Name       string
	Size       int64
	ModifiedAt time.Time
}

// LogsCollector discovers Minikube post-mortem logs.
type LogsCollector struct {
	tempDir string
}

// NewLogsCollector creates a collector for Minikube post-mortem logs.
//
// An empty directory uses the operating system temporary directory.
func NewLogsCollector(tempDir string) *LogsCollector {
	return &LogsCollector{
		tempDir: tempDir,
	}
}

// Collect discovers Minikube post-mortem log files.
func (c *LogsCollector) Collect(ctx context.Context) ([]LogFile, error) {
	if c == nil {
		return nil, errors.New("logs collector cannot be nil")
	}

	if ctx == nil {
		return nil, errors.New("context cannot be nil")
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	tempDir := c.tempDir
	if tempDir == "" {
		tempDir = os.TempDir()
	}

	entries, err := os.ReadDir(tempDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("%w: %s", ErrLogsDirectoryNotFound, tempDir)
		}

		return nil, fmt.Errorf("read temporary directory: %w", err)
	}

	logs := make([]LogFile, 0)

	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		name := entry.Name()

		if !strings.HasPrefix(name, minikubeLogPrefix) {
			continue
		}

		if filepath.Ext(name) != ".log" {
			continue
		}

		if !entry.Type().IsRegular() {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			return nil, fmt.Errorf("inspect log file %q: %w", name, err)
		}

		logs = append(logs, LogFile{
			Path:       filepath.Join(tempDir, name),
			Name:       name,
			Size:       info.Size(),
			ModifiedAt: info.ModTime(),
		})
	}

	sort.Slice(logs, func(i, j int) bool {
		return logs[i].ModifiedAt.After(logs[j].ModifiedAt)
	})

	return logs, nil
}

// Read reads a discovered Minikube log file.
func (c *LogsCollector) Read(ctx context.Context, logFile LogFile) ([]byte, error) {
	if c == nil {
		return nil, errors.New("logs collector cannot be nil")
	}

	if ctx == nil {
		return nil, errors.New("context cannot be nil")
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if logFile.Path == "" {
		return nil, ErrLogFileNotFound
	}

	info, err := os.Stat(logFile.Path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("%w: %s", ErrLogFileNotFound, logFile.Path)
		}

		return nil, fmt.Errorf("inspect log file: %w", err)
	}

	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("log path is not a regular file: %s", logFile.Path)
	}

	content, err := os.ReadFile(logFile.Path)
	if err != nil {
		return nil, fmt.Errorf("read log file: %w", err)
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	return content, nil
}
