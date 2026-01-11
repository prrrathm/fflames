package utils

import (
	"context"
	"fflames-server/config"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"cloud.google.com/go/storage"
	"google.golang.org/api/option"
)

var (
	gcpClient *storage.Client
	gcpBucket *storage.BucketHandle
)

// InitGCPClient initializes the GCP storage client
func InitGCPClient(ctx context.Context) error {
	if config.AppConfig.BucketMode != "gcp" {
		return nil // Skip initialization if not using GCP
	}

	var opts []option.ClientOption
	if config.AppConfig.GCPCredentialsFile != "" {
		opts = append(opts, option.WithCredentialsFile(config.AppConfig.GCPCredentialsFile))
	}

	client, err := storage.NewClient(ctx, opts...)
	if err != nil {
		return fmt.Errorf("failed to create GCP storage client: %w", err)
	}

	gcpClient = client
	gcpBucket = client.Bucket(config.AppConfig.GCPBucketName)

	return nil
}

// CloseGCPClient closes the GCP storage client
func CloseGCPClient() error {
	if gcpClient != nil {
		return gcpClient.Close()
	}
	return nil
}

// UploadToBucket uploads a file to GCP bucket or local bucket based on config
// bucketPath: path within the bucket (e.g., "raw/video123.mp4" or "chunks/video123/720p/segment0.m4s")
func UploadToBucket(ctx context.Context, localFilePath, bucketPath string) (string, error) {
	if config.AppConfig.BucketMode == "gcp" {
		return uploadToGCP(ctx, localFilePath, bucketPath)
	}
	return uploadToLocal(localFilePath, bucketPath)
}

// DownloadFromBucket downloads a file from GCP bucket or local bucket based on config
func DownloadFromBucket(ctx context.Context, bucketPath, localFilePath string) error {
	if config.AppConfig.BucketMode == "gcp" {
		return downloadFromGCP(ctx, bucketPath, localFilePath)
	}
	return downloadFromLocal(bucketPath, localFilePath)
}

// DeleteFromBucket deletes a file from GCP bucket or local bucket based on config
func DeleteFromBucket(ctx context.Context, bucketPath string) error {
	if config.AppConfig.BucketMode == "gcp" {
		return deleteFromGCP(ctx, bucketPath)
	}
	return deleteFromLocal(bucketPath)
}

// ListBucketFiles lists files in a bucket directory
func ListBucketFiles(ctx context.Context, prefix string) ([]string, error) {
	if config.AppConfig.BucketMode == "gcp" {
		return listGCPFiles(ctx, prefix)
	}
	return listLocalFiles(prefix)
}

// SetBucketLifecycle sets TTL on objects in a bucket path (GCP only)
// ttlDays: number of days before automatic deletion
func SetBucketLifecycle(ctx context.Context, prefix string, ttlDays int) error {
	if config.AppConfig.BucketMode != "gcp" {
		return nil // Local mode doesn't support TTL
	}

	if gcpBucket == nil {
		return fmt.Errorf("GCP client not initialized")
	}

	lifecycle := storage.Lifecycle{
		Rules: []storage.LifecycleRule{
			{
				Action: storage.LifecycleAction{Type: storage.DeleteAction},
				Condition: storage.LifecycleCondition{
					AgeInDays:     int64(ttlDays),
					MatchesPrefix: []string{prefix},
				},
			},
		},
	}

	bucketAttrsToUpdate := storage.BucketAttrsToUpdate{
		Lifecycle: &lifecycle,
	}

	_, err := gcpBucket.Update(ctx, bucketAttrsToUpdate)
	if err != nil {
		return fmt.Errorf("failed to set bucket lifecycle: %w", err)
	}

	return nil
}

// --- GCP-specific functions ---

func uploadToGCP(ctx context.Context, localFilePath, bucketPath string) (string, error) {
	if gcpBucket == nil {
		return "", fmt.Errorf("GCP client not initialized")
	}

	file, err := os.Open(localFilePath)
	if err != nil {
		return "", fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	obj := gcpBucket.Object(bucketPath)
	writer := obj.NewWriter(ctx)
	writer.ContentType = getContentType(localFilePath)

	if _, err := io.Copy(writer, file); err != nil {
		writer.Close()
		return "", fmt.Errorf("failed to upload to GCP: %w", err)
	}

	if err := writer.Close(); err != nil {
		return "", fmt.Errorf("failed to close GCP writer: %w", err)
	}

	// Return the GCS URL
	url := fmt.Sprintf("gs://%s/%s", config.AppConfig.GCPBucketName, bucketPath)
	return url, nil
}

func downloadFromGCP(ctx context.Context, bucketPath, localFilePath string) error {
	if gcpBucket == nil {
		return fmt.Errorf("GCP client not initialized")
	}

	// Ensure local directory exists
	if err := os.MkdirAll(filepath.Dir(localFilePath), 0755); err != nil {
		return fmt.Errorf("failed to create local directory: %w", err)
	}

	obj := gcpBucket.Object(bucketPath)
	reader, err := obj.NewReader(ctx)
	if err != nil {
		return fmt.Errorf("failed to create GCP reader: %w", err)
	}
	defer reader.Close()

	file, err := os.Create(localFilePath)
	if err != nil {
		return fmt.Errorf("failed to create local file: %w", err)
	}
	defer file.Close()

	if _, err := io.Copy(file, reader); err != nil {
		return fmt.Errorf("failed to download from GCP: %w", err)
	}

	return nil
}

func deleteFromGCP(ctx context.Context, bucketPath string) error {
	if gcpBucket == nil {
		return fmt.Errorf("GCP client not initialized")
	}

	obj := gcpBucket.Object(bucketPath)
	if err := obj.Delete(ctx); err != nil {
		return fmt.Errorf("failed to delete from GCP: %w", err)
	}

	return nil
}

func listGCPFiles(ctx context.Context, prefix string) ([]string, error) {
	if gcpBucket == nil {
		return nil, fmt.Errorf("GCP client not initialized")
	}

	query := &storage.Query{Prefix: prefix}
	it := gcpBucket.Objects(ctx, query)

	var files []string
	for {
		attrs, err := it.Next()
		if err == storage.ErrObjectNotExist {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to list GCP files: %w", err)
		}
		files = append(files, attrs.Name)
	}

	return files, nil
}

// --- Local bucket functions ---

func uploadToLocal(localFilePath, bucketPath string) (string, error) {
	destPath := filepath.Join(config.AppConfig.LocalBucketPath, bucketPath)

	// Create destination directory
	if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
		return "", fmt.Errorf("failed to create local bucket directory: %w", err)
	}

	// Copy file
	src, err := os.Open(localFilePath)
	if err != nil {
		return "", fmt.Errorf("failed to open source file: %w", err)
	}
	defer src.Close()

	dst, err := os.Create(destPath)
	if err != nil {
		return "", fmt.Errorf("failed to create destination file: %w", err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		return "", fmt.Errorf("failed to copy file: %w", err)
	}

	return destPath, nil
}

func downloadFromLocal(bucketPath, localFilePath string) error {
	srcPath := filepath.Join(config.AppConfig.LocalBucketPath, bucketPath)

	// Create destination directory
	if err := os.MkdirAll(filepath.Dir(localFilePath), 0755); err != nil {
		return fmt.Errorf("failed to create local directory: %w", err)
	}

	// Copy file
	src, err := os.Open(srcPath)
	if err != nil {
		return fmt.Errorf("failed to open source file: %w", err)
	}
	defer src.Close()

	dst, err := os.Create(localFilePath)
	if err != nil {
		return fmt.Errorf("failed to create destination file: %w", err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		return fmt.Errorf("failed to copy file: %w", err)
	}

	return nil
}

func deleteFromLocal(bucketPath string) error {
	fullPath := filepath.Join(config.AppConfig.LocalBucketPath, bucketPath)
	if err := os.Remove(fullPath); err != nil {
		return fmt.Errorf("failed to delete local file: %w", err)
	}
	return nil
}

func listLocalFiles(prefix string) ([]string, error) {
	searchPath := filepath.Join(config.AppConfig.LocalBucketPath, prefix)

	var files []string
	err := filepath.Walk(searchPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			relPath, err := filepath.Rel(config.AppConfig.LocalBucketPath, path)
			if err != nil {
				return err
			}
			files = append(files, relPath)
		}
		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to list local files: %w", err)
	}

	return files, nil
}

// --- Helper functions ---

func getContentType(filename string) string {
	ext := filepath.Ext(filename)
	switch ext {
	case ".mp4":
		return "video/mp4"
	case ".mov":
		return "video/quicktime"
	case ".avi":
		return "video/x-msvideo"
	case ".webm":
		return "video/webm"
	case ".m4s":
		return "video/iso.segment"
	case ".mpd":
		return "application/dash+xml"
	case ".m3u8":
		return "application/vnd.apple.mpegurl"
	default:
		return "application/octet-stream"
	}
}

// GetBucketURL returns a URL for accessing the file based on bucket mode
func GetBucketURL(bucketPath string) string {
	if config.AppConfig.BucketMode == "gcp" {
		return fmt.Sprintf("https://storage.googleapis.com/%s/%s", config.AppConfig.GCPBucketName, bucketPath)
	}
	return filepath.Join(config.AppConfig.LocalBucketPath, bucketPath)
}
