package controllers

import (
	"context"
	"encoding/json"
	"fflames-server/models"
	"fflames-server/repositories"
	"fflames-server/services"
	"fflames-server/utils"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/google/uuid"
)

type DASHController struct {
	videoRepo   *repositories.VideoRepository
	progressSvc *services.UploadProgressService
}

func NewDASHController() *DASHController {
	return &DASHController{
		videoRepo:   repositories.NewVideoRepository(),
		progressSvc: services.GetUploadProgressService(),
	}
}

// ServeVideo serves DASH-MPEG video content with optional quality selection
// GET /dash/serve?video_id=xxx&quality=720p
// If quality is not specified, it attempts to detect based on request headers
func (c *DASHController) ServeVideo(w http.ResponseWriter, r *http.Request) {
	videoID := r.URL.Query().Get("video_id")
	if videoID == "" {
		http.Error(w, "video_id is required", http.StatusBadRequest)
		return
	}

	videoUUID, err := uuid.Parse(videoID)
	if err != nil {
		http.Error(w, "Invalid video_id", http.StatusBadRequest)
		return
	}

	// Get video with variants
	video, err := c.videoRepo.GetVideoWithVariants(r.Context(), videoUUID)
	if err != nil {
		slog.Error("Failed to get video", "error", err, "video_id", videoID)
		http.Error(w, "Video not found", http.StatusNotFound)
		return
	}

	// Check if video is ready
	if video.Status != "completed" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":   video.Status,
			"progress": video.EncodingProgress,
			"message":  "Video is still processing",
		})
		return
	}

	// Get requested quality or auto-detect
	quality := r.URL.Query().Get("quality")
	var variant *models.VideoVariant

	if quality != "" {
		// Use specified quality
		variant, err = c.videoRepo.GetVariantByQuality(r.Context(), videoUUID, quality)
		if err != nil {
			slog.Warn("Requested quality not found, falling back to auto-detection", "quality", quality, "video_id", videoID)
			variant, err = c.detectBestQuality(r.Context(), r, videoUUID)
		}
	} else {
		// Auto-detect quality
		variant, err = c.detectBestQuality(r.Context(), r, videoUUID)
	}

	if err != nil {
		slog.Error("Failed to get video variant", "error", err, "video_id", videoID)
		http.Error(w, "No suitable quality found", http.StatusNotFound)
		return
	}

	// Return variant information with manifest URL and chunk details
	response := map[string]interface{}{
		"video_id":            video.ID,
		"quality":             variant.QualityLabel,
		"width":               variant.Width,
		"height":              variant.Height,
		"bitrate_kbps":        variant.BitrateKbps,
		"video_codec":         variant.VideoCodec,
		"audio_codec":         variant.AudioCodec,
		"manifest_url":        variant.PlaylistURL,
		"segment_duration_ms": variant.SegmentDurationMs,
		"total_segments":      variant.TotalSegments,
		"duration_ms":         video.DurationMs,
		"available_qualities": getAvailableQualities(video.Variants),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// UploadVideo handles video upload with optional compression
// POST /api/upload/video
// Form fields: video (file), user_id, compress (true/false), caption (optional)
func (c *DASHController) UploadVideo(w http.ResponseWriter, r *http.Request) {
	// Parse multipart form (max 500MB)
	if err := r.ParseMultipartForm(500 << 20); err != nil {
		http.Error(w, "Failed to parse form", http.StatusBadRequest)
		return
	}

	// Get user ID
	userIDStr := r.FormValue("user_id")
	if userIDStr == "" {
		http.Error(w, "user_id is required", http.StatusBadRequest)
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		http.Error(w, "Invalid user_id", http.StatusBadRequest)
		return
	}

	// Get compress flag
	compressStr := r.FormValue("compress")
	compress := compressStr == "true"

	// Get caption (optional)
	caption := r.FormValue("caption")
	var captionPtr *string
	if caption != "" {
		captionPtr = &caption
	}

	// Get uploaded file
	file, header, err := r.FormFile("video")
	if err != nil {
		http.Error(w, "video file is required", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Validate file type
	if !utils.IsVideoFormatSupported(header.Filename) {
		http.Error(w, fmt.Sprintf("Unsupported video format. Supported: %v", utils.GetSupportedVideoFormats()), http.StatusBadRequest)
		return
	}

	// Generate upload ID
	uploadID := uuid.New().String()

	// Initialize progress tracking
	progress := services.NewUploadProgress(uploadID)
	if err := c.progressSvc.UpdateProgress(r.Context(), progress); err != nil {
		slog.Error("Failed to initialize progress", "error", err)
	}

	// Save uploaded file temporarily
	tempDir := filepath.Join(os.TempDir(), "fflames-uploads", uploadID)
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		http.Error(w, "Failed to create temp directory", http.StatusInternalServerError)
		return
	}

	tempFilePath := filepath.Join(tempDir, header.Filename)
	destFile, err := os.Create(tempFilePath)
	if err != nil {
		http.Error(w, "Failed to save file", http.StatusInternalServerError)
		return
	}

	// Copy with progress tracking
	totalBytes := header.Size
	var bytesWritten int64
	buf := make([]byte, 32*1024) // 32KB buffer

	for {
		nr, err := file.Read(buf)
		if nr > 0 {
			nw, ew := destFile.Write(buf[0:nr])
			if nw > 0 {
				bytesWritten += int64(nw)
			}
			if ew != nil {
				destFile.Close()
				http.Error(w, "Failed to write file", http.StatusInternalServerError)
				return
			}

			// Update progress every 1MB
			if bytesWritten%1048576 == 0 || bytesWritten == totalBytes {
				uploadProgress := services.UploadingProgress(uploadID, bytesWritten, totalBytes)
				c.progressSvc.UpdateProgress(r.Context(), uploadProgress)
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			destFile.Close()
			http.Error(w, "Failed to read file", http.StatusInternalServerError)
			return
		}
	}
	destFile.Close()

	// Get video info
	videoInfo, err := utils.GetVideoInfo(tempFilePath)
	if err != nil {
		slog.Error("Failed to get video info", "error", err)
		http.Error(w, "Failed to process video", http.StatusInternalServerError)
		return
	}

	// Create video record
	videoID := uuid.New()
	video := &models.Video{
		ID:                    videoID,
		UserID:                userID,
		Caption:               captionPtr,
		DurationMs:            videoInfo.DurationMs,
		Width:                 &videoInfo.Width,
		Height:                &videoInfo.Height,
		OriginalFileSizeBytes: &videoInfo.FileSizeBytes,
		Status:                "processing",
		EncodingProgress:      0,
		Visibility:            "public",
		AllowComments:         true,
		AllowDuets:            true,
		AllowStitches:         true,
	}

	if err := c.videoRepo.CreateVideo(r.Context(), video); err != nil {
		slog.Error("Failed to create video record", "error", err)
		http.Error(w, "Failed to create video", http.StatusInternalServerError)
		return
	}

	// Return upload ID and video ID immediately
	response := map[string]string{
		"upload_id": uploadID,
		"video_id":  videoID.String(),
		"message":   "Upload successful, processing started",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(response)

	// Process video asynchronously
	go c.processVideoAsync(context.Background(), videoID, uploadID, tempFilePath, compress)
}

// UploadProgress streams upload/processing progress via SSE
// GET /api/upload/progress?upload_id=xxx
func (c *DASHController) UploadProgress(w http.ResponseWriter, r *http.Request) {
	uploadID := r.URL.Query().Get("upload_id")
	if uploadID == "" {
		http.Error(w, "upload_id is required", http.StatusBadRequest)
		return
	}

	// Set SSE headers
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	// Get current progress first
	currentProgress, err := c.progressSvc.GetProgress(r.Context(), uploadID)
	if err != nil {
		// If not found, send initial state
		currentProgress = services.NewUploadProgress(uploadID)
	}

	// Send initial progress
	if err := writeSSEEvent(w, currentProgress); err != nil {
		return
	}

	// Flush to ensure client receives initial data
	if flusher, ok := w.(http.Flusher); ok {
		flusher.Flush()
	}

	// Subscribe to updates
	progressChan := c.progressSvc.Subscribe(uploadID)
	defer c.progressSvc.Unsubscribe(uploadID, progressChan)

	// Create a ticker for keep-alive comments every 30 seconds
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	// Listen for updates or client disconnect
	for {
		select {
		case progress, ok := <-progressChan:
			if !ok {
				return // Channel closed
			}

			if err := writeSSEEvent(w, progress); err != nil {
				return
			}

			// Flush after each event
			if flusher, ok := w.(http.Flusher); ok {
				flusher.Flush()
			}

			// Close connection if completed or failed
			if progress.Stage == "completed" || progress.Stage == "failed" {
				return
			}

		case <-ticker.C:
			// Send keep-alive comment
			fmt.Fprintf(w, ": keep-alive\n\n")
			if flusher, ok := w.(http.Flusher); ok {
				flusher.Flush()
			}

		case <-r.Context().Done():
			// Client disconnected
			return
		}
	}
}

// Helper methods

func (c *DASHController) detectBestQuality(ctx context.Context, r *http.Request, videoID uuid.UUID) (*models.VideoVariant, error) {
	// Try to estimate bandwidth from request headers
	// This is a simplified approach - in production, you might use:
	// 1. Network Information API data sent from client
	// 2. Historical bandwidth data for this user
	// 3. Client hints headers

	// Check for Downlink header (Network Information API)
	downlink := r.Header.Get("Downlink")
	if downlink != "" {
		// Downlink is in Mbps
		mbps, err := strconv.ParseFloat(downlink, 64)
		if err == nil {
			// Convert to Kbps and find best variant
			maxBitrateKbps := int(mbps * 1000 * 0.8) // Use 80% of available bandwidth
			return c.videoRepo.GetBestVariantForBitrate(ctx, videoID, maxBitrateKbps)
		}
	}

	// Check Save-Data header (user wants to save data)
	if r.Header.Get("Save-Data") == "on" {
		// Return lowest quality
		variants, err := c.videoRepo.GetVariantsByVideoID(ctx, videoID)
		if err != nil || len(variants) == 0 {
			return nil, err
		}
		return &variants[len(variants)-1], nil // Last one is lowest quality
	}

	// Default: return 720p if available, otherwise highest quality
	variant, err := c.videoRepo.GetVariantByQuality(ctx, videoID, "720p")
	if err == nil {
		return variant, nil
	}

	// Fall back to highest quality
	variants, err := c.videoRepo.GetVariantsByVideoID(ctx, videoID)
	if err != nil || len(variants) == 0 {
		return nil, fmt.Errorf("no variants available")
	}
	return &variants[0], nil
}

func (c *DASHController) processVideoAsync(ctx context.Context, videoID uuid.UUID, uploadID, filePath string, compress bool) {
	defer os.RemoveAll(filepath.Dir(filePath)) // Clean up temp directory

	// Upload to bucket
	rawFileName := fmt.Sprintf("%s%s", videoID.String(), filepath.Ext(filePath))
	rawBucketPath := fmt.Sprintf("raw/%s", rawFileName)

	_, err := utils.UploadToBucket(ctx, filePath, rawBucketPath)
	if err != nil {
		slog.Error("Failed to upload raw video to bucket", "error", err)
		c.progressSvc.UpdateProgress(ctx, services.FailedProgress(uploadID, "Failed to upload to storage"))
		c.videoRepo.UpdateVideoStatus(ctx, videoID, "failed", 0)
		return
	}

	// Process video for DASH
	c.progressSvc.UpdateProgress(ctx, services.EncodingProgress(uploadID, "multiple", 10))

	variants, manifestURL, err := utils.ChunkVideoForStreaming(ctx, videoID, rawFileName, compress)
	if err != nil {
		slog.Error("Failed to process video", "error", err)
		c.progressSvc.UpdateProgress(ctx, services.FailedProgress(uploadID, "Failed to process video"))
		c.videoRepo.UpdateVideoStatus(ctx, videoID, "failed", 0)
		return
	}

	// Save variants to database
	if err := c.videoRepo.CreateVariants(ctx, variants); err != nil {
		slog.Error("Failed to save variants", "error", err)
		c.progressSvc.UpdateProgress(ctx, services.FailedProgress(uploadID, "Failed to save video data"))
		c.videoRepo.UpdateVideoStatus(ctx, videoID, "failed", 0)
		return
	}

	// Update video with manifest URL
	manifestURLStr := manifestURL
	c.videoRepo.UpdateVideoStatus(ctx, videoID, "completed", 100)

	// Store manifest URL (you may want to add a field to the Video model for this)
	_ = manifestURLStr // Use this to update the video model if needed

	// Update progress to completed
	c.progressSvc.UpdateProgress(ctx, services.CompletedProgress(uploadID))

	slog.Info("Video processing completed", "video_id", videoID, "upload_id", uploadID)
}

func writeSSEEvent(w http.ResponseWriter, progress *services.UploadProgress) error {
	data, err := json.Marshal(progress)
	if err != nil {
		return err
	}

	fmt.Fprintf(w, "data: %s\n\n", data)
	return nil
}

func getAvailableQualities(variants []models.VideoVariant) []string {
	qualities := make([]string, len(variants))
	for i, v := range variants {
		qualities[i] = v.QualityLabel
	}
	return qualities
}
