package infra

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/moasq/go-b2b-starter/pkg/file_manager/domain"
	"github.com/moasq/go-b2b-starter/pkg/logger"
)

type mockR2Repository struct {
	logger logger.Logger
}

// NewMockR2Repository creates a mock R2 repository for development mode
// This repository simulates R2 operations by persisting files under `.local_r2/`.
func NewMockR2Repository(log logger.Logger) domain.R2Repository {
	return &mockR2Repository{
		logger: log,
	}
}

func localPathForKey(objectKey string) string {
	// Clean and prevent simple path traversal
	cleaned := filepath.Clean(objectKey)
	if strings.HasPrefix(cleaned, "..") {
		cleaned = filepath.Base(cleaned)
	}
	return filepath.Join(".local_r2", cleaned)
}

func (m *mockR2Repository) UploadObject(ctx context.Context, objectKey string, content io.Reader, size int64, contentType string) error {
	m.logger.Warn("Mock R2: Persisting file to local dev storage", map[string]any{
		"object_key":   objectKey,
		"size":         size,
		"content_type": contentType,
		"path":         localPathForKey(objectKey),
	})

	data, err := io.ReadAll(content)
	if err != nil {
		return fmt.Errorf("mock r2: failed to read content: %w", err)
	}

	localPath := localPathForKey(objectKey)
	dir := filepath.Dir(localPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("mock r2: failed to create dir: %w", err)
	}

	if err := os.WriteFile(localPath, data, 0o644); err != nil {
		return fmt.Errorf("mock r2: failed to write file: %w", err)
	}

	return nil
}

func (m *mockR2Repository) DownloadObject(ctx context.Context, objectKey string) (io.ReadCloser, error) {
	localPath := localPathForKey(objectKey)
	m.logger.Info("Mock R2: Downloading file from local dev storage", map[string]any{
		"object_key": objectKey,
		"path":       localPath,
	})

	data, err := os.ReadFile(localPath)
	if err != nil {
		if os.IsNotExist(err) {
			// Keep previous behavior of returning empty reader but log the absence
			m.logger.Warn("Mock R2: file not found in local dev storage, returning empty reader", map[string]any{"object_key": objectKey})
			return io.NopCloser(strings.NewReader("")), nil
		}
		return nil, fmt.Errorf("mock r2: failed to read file: %w", err)
	}

	return io.NopCloser(bytes.NewReader(data)), nil
}

func (m *mockR2Repository) DeleteObject(ctx context.Context, objectKey string) error {
	localPath := localPathForKey(objectKey)
	m.logger.Warn("Mock R2: Deleting local dev storage object", map[string]any{
		"object_key": objectKey,
		"path":       localPath,
	})

	if err := os.Remove(localPath); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("mock r2: failed to delete file: %w", err)
	}

	return nil
}

func (m *mockR2Repository) GetPresignedURL(ctx context.Context, objectKey string, expiryHours int) (string, error) {
	localPath := localPathForKey(objectKey)
	abs, err := filepath.Abs(localPath)
	if err != nil {
		// Fallback to previous mock URL
		return fmt.Sprintf("https://mock-r2-storage.example.com/%s?expires=%dh", objectKey, expiryHours), nil
	}
	return fmt.Sprintf("file://%s", abs), nil
}

func (m *mockR2Repository) ObjectExists(ctx context.Context, objectKey string) (bool, error) {
	localPath := localPathForKey(objectKey)
	m.logger.Debug("Mock R2: Checking local object existence", map[string]any{"object_key": objectKey, "path": localPath})
	if _, err := os.Stat(localPath); err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, fmt.Errorf("mock r2: stat error: %w", err)
	}
	return true, nil
}
