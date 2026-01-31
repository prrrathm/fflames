package dash

import (
	"context"
	"encoding/json"
	dashdto "fflames-server/dto/dash"
	"fflames-server/logger"
	"fflames-server/models"
	videorepo "fflames-server/repositories/video"
	"fflames-server/services"
	"fflames-server/services/redis"
	"fflames-server/utils"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/google/uuid"
)

type Controller struct {
	videoRepo   *videorepo.Repository
	progressSvc *services.UploadProgressService
}

func NewController() *Controller {
	return &Controller{
		videoRepo:   videorepo.NewRepository(),
		progressSvc: services.GetUploadProgressService(),
	}
}

func (c *Controller) ServeVideo(w http.ResponseWriter, r *http.Request) {
	data := dashdto.GetServeVideoData(r.Context())
	videoUUID := data.VideoID
	quality := data.Quality

	video, err := c.videoRepo.GetVideoWithVariants(r.Context(), videoUUID)
	if err != nil {
		logger.Error("Failed to get video", "error", err, "video_id", videoUUID)
		http.Error(w, "Video not found", http.StatusNotFound)
		return
	}

	if video.Status != "completed" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		json.NewEncoder(w).Encode(dashdto.ServeVideoProcessingResponse{
			Status:           video.Status,
			EncodingProgress: video.EncodingProgress,
			Message:          "Video is still processing",
		})
		return
	}

	var variant *models.VideoVariant

	if quality != "" {
		variant, err = c.videoRepo.GetVariantByQuality(r.Context(), videoUUID, quality)
		if err != nil {
			logger.Warn("Requested quality not found, falling back to auto-detection", "quality", quality, "video_id", videoUUID)
			variant, err = c.detectBestQuality(r.Context(), r, videoUUID)
		}
	} else {
		variant, err = c.detectBestQuality(r.Context(), r, videoUUID)
	}

	if err != nil {
		logger.Error("Failed to get video variant", "error", err, "video_id", videoUUID)
		http.Error(w, "No suitable quality found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(dashdto.ServeVideoResponse{
		VideoID:            video.ID,
		Quality:            variant.QualityLabel,
		Width:              variant.Width,
		Height:             variant.Height,
		BitrateKbps:        variant.BitrateKbps,
		VideoCodec:         variant.VideoCodec,
		AudioCodec:         variant.AudioCodec,
		ManifestURL:        variant.PlaylistURL,
		SegmentDurationMs:  variant.SegmentDurationMs,
		TotalSegments:      variant.TotalSegments,
		DurationMs:         video.DurationMs,
		AvailableQualities: getAvailableQualities(video.Variants),
	})
}

func (c *Controller) UploadVideo(w http.ResponseWriter, r *http.Request) {
	vdata := dashdto.GetUploadVideoData(r.Context())
	file := vdata.File
	header := vdata.Header
	compress := vdata.Compress
	caption := vdata.Caption
	defer file.Close()

	authCookie, _ := r.Cookie("authID")
	authId := authCookie.Value

	redisUserKey := fmt.Sprintf("user::%s", authId)
	userInfoJSON, err := redis.Client.Get(r.Context(), redisUserKey).Result()
	if err != nil {
		logger.Error("Failed to get user info from Redis", "error", err, "authId", authId)
		http.Error(w, "Unauthorized: session expired", http.StatusUnauthorized)
		return
	}

	var userInfo map[string]any
	if err := json.Unmarshal([]byte(userInfoJSON), &userInfo); err != nil {
		logger.Error("Failed to parse user info from Redis", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	userIDStr, ok := userInfo["user_id"].(string)
	if !ok || userIDStr == "" {
		logger.Error("user_id not found in Redis user info")
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		logger.Error("Invalid user_id in Redis", "error", err, "user_id", userIDStr)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	var captionPtr *string
	if caption != "" {
		captionPtr = &caption
	}

	uploadID := uuid.New().String()
	videoID := uuid.New()

	progress := services.NewUploadProgress(uploadID)
	if err := c.progressSvc.UpdateProgress(r.Context(), progress); err != nil {
		logger.Error("Failed to initialize progress", "error", err)
		http.Error(w, "Failed to initialize upload", http.StatusInternalServerError)
		return
	}

	tempDir := filepath.Join(os.TempDir(), "fflames-uploads", uploadID)
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		logger.Error("Failed to create temp directory", "error", err)
		http.Error(w, "Failed to create temp directory", http.StatusInternalServerError)
		return
	}

	tempFilePath := filepath.Join(tempDir, header.Filename)
	destFile, err := os.Create(tempFilePath)
	if err != nil {
		logger.Error("Failed to create file", "error", err)
		http.Error(w, "Failed to create file", http.StatusInternalServerError)
		return
	}
	defer destFile.Close()

	totalBytes := header.Size
	var bytesWritten int64
	buf := make([]byte, 32*1024)

	for {
		nr, err := file.Read(buf)
		if nr > 0 {
			nw, ew := destFile.Write(buf[0:nr])
			if nw > 0 {
				bytesWritten += int64(nw)
			}
			if ew != nil {
				logger.Error("Failed to write file", "error", ew)
				http.Error(w, "Failed to write file", http.StatusInternalServerError)
				return
			}

			if bytesWritten%(256*1024) == 0 {
				uploadProgress := services.UploadingProgress(uploadID, bytesWritten, totalBytes)
				c.progressSvc.UpdateProgress(r.Context(), uploadProgress)
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			logger.Error("Failed to read file", "error", err)
			http.Error(w, "Failed to read file", http.StatusInternalServerError)
			return
		}
	}

	c.progressSvc.UpdateProgress(r.Context(), services.UploadingProgress(uploadID, totalBytes, totalBytes))

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(dashdto.UploadVideoResponse{
		UploadID: uploadID,
		VideoID:  videoID.String(),
		Message:  "Upload received, processing started",
	})

	go c.processVideoFromFile(context.Background(), uploadID, videoID, userID, tempFilePath, compress, captionPtr)
}

func (c *Controller) UploadProgress(w http.ResponseWriter, r *http.Request) {
	pdata := dashdto.GetUploadProgressData(r.Context())
	uploadID := pdata.UploadID

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	currentProgress, err := c.progressSvc.GetProgress(r.Context(), uploadID)
	if err != nil {
		currentProgress = services.NewUploadProgress(uploadID)
	}

	if err := writeSSEEvent(w, currentProgress); err != nil {
		return
	}

	if flusher, ok := w.(http.Flusher); ok {
		flusher.Flush()
	}

	progressChan := c.progressSvc.Subscribe(uploadID)
	defer c.progressSvc.Unsubscribe(uploadID, progressChan)

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case progress, ok := <-progressChan:
			if !ok {
				return
			}

			if err := writeSSEEvent(w, progress); err != nil {
				return
			}

			if flusher, ok := w.(http.Flusher); ok {
				flusher.Flush()
			}

			if progress.Stage == "completed" || progress.Stage == "failed" {
				return
			}

		case <-ticker.C:
			fmt.Fprintf(w, ": keep-alive\n\n")
			if flusher, ok := w.(http.Flusher); ok {
				flusher.Flush()
			}

		case <-r.Context().Done():
			return
		}
	}
}

func (c *Controller) detectBestQuality(ctx context.Context, r *http.Request, videoID uuid.UUID) (*models.VideoVariant, error) {
	downlink := r.Header.Get("Downlink")
	if downlink != "" {
		mbps, err := strconv.ParseFloat(downlink, 64)
		if err == nil {
			maxBitrateKbps := int(mbps * 1000 * 0.8)
			return c.videoRepo.GetBestVariantForBitrate(ctx, videoID, maxBitrateKbps)
		}
	}

	if r.Header.Get("Save-Data") == "on" {
		variants, err := c.videoRepo.GetVariantsByVideoID(ctx, videoID)
		if err != nil || len(variants) == 0 {
			return nil, err
		}
		return &variants[len(variants)-1], nil
	}

	variant, err := c.videoRepo.GetVariantByQuality(ctx, videoID, "720p")
	if err == nil {
		return variant, nil
	}

	variants, err := c.videoRepo.GetVariantsByVideoID(ctx, videoID)
	if err != nil || len(variants) == 0 {
		return nil, fmt.Errorf("no variants available")
	}
	return &variants[0], nil
}

func (c *Controller) processVideoFromFile(ctx context.Context, uploadID string, videoID, userID uuid.UUID, filePath string, compress bool, captionPtr *string) {
	defer os.RemoveAll(filepath.Dir(filePath))

	videoInfo, err := utils.GetVideoInfo(filePath)
	if err != nil {
		logger.Error("Failed to get video info", "error", err, "upload_id", uploadID)
		c.progressSvc.UpdateProgress(ctx, services.FailedProgress(uploadID, "Failed to process video"))
		return
	}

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

	if err := c.videoRepo.CreateVideo(ctx, video); err != nil {
		logger.Error("Video upload failed: create record", "error", err, "video_id", videoID)
		c.progressSvc.UpdateProgress(ctx, services.FailedProgress(uploadID, "Failed to create video"))
		return
	}

	c.processVideoAsync(ctx, videoID, uploadID, filePath, compress)
}

func (c *Controller) processVideoAsync(ctx context.Context, videoID uuid.UUID, uploadID, filePath string, compress bool) {
	rawFileName := fmt.Sprintf("%s%s", videoID.String(), filepath.Ext(filePath))
	rawBucketPath := fmt.Sprintf("raw/%s", rawFileName)

	_, err := utils.UploadToBucket(ctx, filePath, rawBucketPath)
	if err != nil {
		logger.Error("Failed to upload raw video to bucket", "error", err)
		c.progressSvc.UpdateProgress(ctx, services.FailedProgress(uploadID, "Failed to upload to storage"))
		c.videoRepo.UpdateVideoStatus(ctx, videoID, "failed", 0)
		return
	}

	thumbnailPath := filepath.Join(filepath.Dir(filePath), "thumbnail.jpg")
	if err := utils.GenerateThumbnail(filePath, thumbnailPath, 1000); err != nil {
		logger.Warn("Failed to generate thumbnail", "error", err)
	} else {
		thumbnailBucketPath := fmt.Sprintf("thumbnails/%s.jpg", videoID.String())
		_, err := utils.UploadToBucket(ctx, thumbnailPath, thumbnailBucketPath)
		if err != nil {
			logger.Warn("Failed to upload thumbnail", "error", err)
		} else {
			video, err := c.videoRepo.GetVideoByID(ctx, videoID)
			if err == nil {
				thumbnailURLStr := utils.GetBucketURL(thumbnailBucketPath)
				video.ThumbnailURL = &thumbnailURLStr
				c.videoRepo.UpdateVideo(ctx, video)
			}
		}
		os.Remove(thumbnailPath)
	}

	c.progressSvc.UpdateProgress(ctx, services.EncodingProgress(uploadID, "multiple", 10))

	variants, manifestURL, err := utils.ChunkVideoForStreaming(ctx, videoID, rawFileName, compress)
	if err != nil {
		logger.Error("Failed to process video", "error", err)
		c.progressSvc.UpdateProgress(ctx, services.FailedProgress(uploadID, "Failed to process video"))
		c.videoRepo.UpdateVideoStatus(ctx, videoID, "failed", 0)
		return
	}

	if err := c.videoRepo.CreateVariants(ctx, variants); err != nil {
		logger.Error("Failed to save variants", "error", err)
		c.progressSvc.UpdateProgress(ctx, services.FailedProgress(uploadID, "Failed to save video data"))
		c.videoRepo.UpdateVideoStatus(ctx, videoID, "failed", 0)
		return
	}

	manifestURLStr := manifestURL
	c.videoRepo.UpdateVideoStatus(ctx, videoID, "completed", 100)
	_ = manifestURLStr

	c.progressSvc.UpdateProgress(ctx, services.CompletedProgress(uploadID))

	logger.Info("Video processing completed", "video_id", videoID, "upload_id", uploadID)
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
