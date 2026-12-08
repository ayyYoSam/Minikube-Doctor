package collector

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

var (
	ErrAuditLogNotFound = errors.New("minikube audit log not found")
	ErrAuditLogEmpty    = errors.New("minikube audit log is empty")
)

const auditLogRelativePath = "logs/audit.json"

// AuditLog contains the collected Minikube audit log information.
type AuditLog struct {
	Path       string
	Size       int64
	ModifiedAt time.Time
	Content    []byte
	Available  bool
}

// AuditCollector discovers and reads the Minikube audit log.
type AuditCollector struct {
	minikubeHome string
}

// NewAuditCollector creates an audit collector.
//
// An empty home directory uses the default Minikube home directory.
func NewAuditCollector(minikubeHome string) *AuditCollector {
	return &AuditCollector{
		minikubeHome: minikubeHome,
	}
}

// Collect reads the Minikube audit log.
func (c *AuditCollector) Collect(ctx context.Context) (*AuditLog, error) {
	if c == nil {
		return nil, errors.New("audit collector cannot be nil")
	}

	if ctx == nil {
		return nil, errors.New("context cannot be nil")
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	home := c.minikubeHome

	if home == "" {
		userHome, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("resolve user home directory: %w", err)
		}

		home = filepath.Join(userHome, ".minikube")
	}

	path := filepath.Join(home, auditLogRelativePath)

	info, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("%w: %s", ErrAuditLogNotFound, path)
		}

		return nil, fmt.Errorf("inspect audit log: %w", err)
	}

	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("audit log is not a regular file: %s", path)
	}

	if info.Size() == 0 {
		return nil, fmt.Errorf("%w: %s", ErrAuditLogEmpty, path)
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read audit log: %w", err)
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if len(content) == 0 {
		return nil, fmt.Errorf("%w: %s", ErrAuditLogEmpty, path)
	}

	return &AuditLog{
		Path:       path,
		Size:       info.Size(),
		ModifiedAt: info.ModTime(),
		Content:    content,
		Available:  true,
	}, nil
}
