package utils

import (
	"context"
	"encoding/json"
	"fflames-server/config"
	"fflames-server/models"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

// VideoInfo contains metadata about a video file
type VideoInfo struct {
	Width         int
	Height        int
	DurationMs    int
	BitrateKbps   int
	Codec         string
	FrameRate     float64
	FileSizeBytes int64
}

// QualityPreset defines encoding parameters for a quality level
type QualityPreset struct {
	Label       string
	Width       int
	Height      int
	BitrateKbps int
	VideoCodec  string
	AudioCodec  string
}

// Standard quality presets for adaptive streaming
var QualityPresets = []QualityPreset{
	{Label: "360p", Width: 640, Height: 360, BitrateKbps: 800, VideoCodec: "h264", AudioCodec: "aac"},
	{Label: "480p", Width: 854, Height: 480, BitrateKbps: 1400, VideoCodec: "h264", AudioCodec: "aac"},
	{Label: "720p", Width: 1280, Height: 720, BitrateKbps: 2800, VideoCodec: "h264", AudioCodec: "aac"},
	{Label: "1080p", Width: 1920, Height: 1080, BitrateKbps: 5000, VideoCodec: "h264", AudioCodec: "aac"},
}

// GetVideoInfo extracts metadata from a video file using ffprobe
func GetVideoInfo(videoPath string) (*VideoInfo, error) {
	cmd := exec.Command("ffprobe",
		"-v", "quiet",
		"-print_format", "json",
		"-show_format",
		"-show_streams",
		videoPath,
	)

	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("ffprobe failed: %w", err)
	}

	var result struct {
		Format struct {
			Duration string `json:"duration"`
			BitRate  string `json:"bit_rate"`
			Size     string `json:"size"`
		} `json:"format"`
		Streams []struct {
			CodecType  string `json:"codec_type"`
			CodecName  string `json:"codec_name"`
			Width      int    `json:"width"`
			Height     int    `json:"height"`
			RFrameRate string `json:"r_frame_rate"`
		} `json:"streams"`
	}

	if err := json.Unmarshal(output, &result); err != nil {
		return nil, fmt.Errorf("failed to parse ffprobe output: %w", err)
	}

	info := &VideoInfo{}

	// Parse duration
	if duration, err := strconv.ParseFloat(result.Format.Duration, 64); err == nil {
		info.DurationMs = int(duration * 1000)
	}

	// Parse bitrate
	if bitrate, err := strconv.ParseInt(result.Format.BitRate, 10, 64); err == nil {
		info.BitrateKbps = int(bitrate / 1000)
	}

	// Parse file size
	if size, err := strconv.ParseInt(result.Format.Size, 10, 64); err == nil {
		info.FileSizeBytes = size
	}

	// Get video stream info
	for _, stream := range result.Streams {
		if stream.CodecType == "video" {
			info.Width = stream.Width
			info.Height = stream.Height
			info.Codec = stream.CodecName

			// Parse frame rate (format: "30/1" or "30000/1001")
			if parts := strings.Split(stream.RFrameRate, "/"); len(parts) == 2 {
				num, _ := strconv.ParseFloat(parts[0], 64)
				den, _ := strconv.ParseFloat(parts[1], 64)
				if den > 0 {
					info.FrameRate = num / den
				}
			}
			break
		}
	}

	return info, nil
}

// CompressVideo performs lossless or near-lossless compression on a video
// Supports: .mp4, .mov, .avi, .webm
func CompressVideo(inputPath, outputPath string, lossless bool) error {
	// Ensure output directory exists
	if err := os.MkdirAll(filepath.Dir(outputPath), 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	args := []string{
		"-i", inputPath,
		"-c:v", "libx264", // H.264 codec
	}

	if lossless {
		// Lossless compression using H.264 preset
		args = append(args,
			"-preset", "slow",
			"-crf", "0", // Lossless quality
		)
	} else {
		// High-quality compression (visually lossless)
		args = append(args,
			"-preset", "medium",
			"-crf", "18", // Near-lossless quality (lower = better)
		)
	}

	// Audio codec (copy to avoid re-encoding audio)
	args = append(args,
		"-c:a", "aac",
		"-b:a", "192k",
		"-movflags", "+faststart", // Enable fast start for web playback
		"-y", // Overwrite output file
		outputPath,
	)

	cmd := exec.Command("ffmpeg", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("compression failed: %w", err)
	}

	return nil
}

// ProcessVideoForDASH processes a raw video into DASH-MPEG format with multiple quality variants
// This creates the chunked segments and manifest files for adaptive streaming
func ProcessVideoForDASH(ctx context.Context, videoID uuid.UUID, rawVideoPath string) ([]*models.VideoVariant, string, error) {
	// Get video info to determine appropriate quality levels
	info, err := GetVideoInfo(rawVideoPath)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get video info: %w", err)
	}

	// Filter quality presets based on input resolution
	var selectedPresets []QualityPreset
	for _, preset := range QualityPresets {
		if preset.Height <= info.Height {
			selectedPresets = append(selectedPresets, preset)
		}
	}

	if len(selectedPresets) == 0 {
		// If input is smaller than 360p, use a single quality
		selectedPresets = []QualityPreset{{
			Label:       "source",
			Width:       info.Width,
			Height:      info.Height,
			BitrateKbps: info.BitrateKbps,
			VideoCodec:  "h264",
			AudioCodec:  "aac",
		}}
	}

	// Create working directory for this video
	workDir := filepath.Join(os.TempDir(), "fflames-encoding", videoID.String())
	if err := os.MkdirAll(workDir, 0755); err != nil {
		return nil, "", fmt.Errorf("failed to create work directory: %w", err)
	}
	defer os.RemoveAll(workDir) // Clean up temp files

	variants := make([]*models.VideoVariant, 0, len(selectedPresets))

	// Encode each quality variant
	for _, preset := range selectedPresets {
		variant, err := encodeVariant(ctx, videoID, rawVideoPath, preset, workDir, info)
		if err != nil {
			return nil, "", fmt.Errorf("failed to encode %s variant: %w", preset.Label, err)
		}
		variants = append(variants, variant)
	}

	// Generate DASH manifest (.mpd file)
	manifestPath, err := generateDASHManifest(ctx, videoID, variants, workDir, info)
	if err != nil {
		return nil, "", fmt.Errorf("failed to generate DASH manifest: %w", err)
	}

	return variants, manifestPath, nil
}

// encodeVariant encodes a single quality variant with chunking
func encodeVariant(ctx context.Context, videoID uuid.UUID, inputPath string, preset QualityPreset, workDir string, info *VideoInfo) (*models.VideoVariant, error) {
	variantID := uuid.New()
	outputDir := filepath.Join(workDir, preset.Label)
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create variant directory: %w", err)
	}

	// Calculate number of chunks
	chunkDurationSec := float64(config.AppConfig.VideoChunkDurationMs) / 1000.0
	totalDurationSec := float64(info.DurationMs) / 1000.0
	numChunks := int(totalDurationSec/chunkDurationSec) + 1

	// FFmpeg command for DASH segmentation
	initSegmentPath := filepath.Join(outputDir, "init.mp4")

	args := []string{
		"-i", inputPath,
		"-c:v", "libx264",
		"-preset", "medium",
		"-b:v", fmt.Sprintf("%dk", preset.BitrateKbps),
		"-maxrate", fmt.Sprintf("%dk", preset.BitrateKbps*2),
		"-bufsize", fmt.Sprintf("%dk", preset.BitrateKbps*4),
		"-vf", fmt.Sprintf("scale=%d:%d", preset.Width, preset.Height),
		"-c:a", "aac",
		"-b:a", "128k",
		"-f", "dash",
		"-seg_duration", fmt.Sprintf("%.1f", chunkDurationSec),
		"-init_seg_name", "init.mp4",
		"-media_seg_name", "chunk_$Number%03d$.m4s",
		"-use_template", "1",
		"-use_timeline", "1",
		"-single_file", "0",
		"-y",
		filepath.Join(outputDir, "manifest.mpd"),
	}

	cmd := exec.Command("ffmpeg", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("encoding failed: %w", err)
	}

	// Upload chunks to bucket
	var totalSize int64
	chunkFiles, err := filepath.Glob(filepath.Join(outputDir, "chunk_*.m4s"))
	if err != nil {
		return nil, fmt.Errorf("failed to list chunks: %w", err)
	}

	// Upload init segment
	initBucketPath := fmt.Sprintf("chunks/%s/%s/init.mp4", videoID.String(), preset.Label)
	if _, err := UploadToBucket(ctx, initSegmentPath, initBucketPath); err != nil {
		return nil, fmt.Errorf("failed to upload init segment: %w", err)
	}

	// Upload chunks
	for _, chunkFile := range chunkFiles {
		stat, _ := os.Stat(chunkFile)
		totalSize += stat.Size()

		chunkName := filepath.Base(chunkFile)
		bucketPath := fmt.Sprintf("chunks/%s/%s/%s", videoID.String(), preset.Label, chunkName)

		if _, err := UploadToBucket(ctx, chunkFile, bucketPath); err != nil {
			return nil, fmt.Errorf("failed to upload chunk %s: %w", chunkName, err)
		}
	}

	// Create variant model
	playlistURL := GetBucketURL(fmt.Sprintf("chunks/%s/%s/manifest.mpd", videoID.String(), preset.Label))
	now := time.Now()

	variant := &models.VideoVariant{
		ID:                  variantID,
		VideoID:             videoID,
		QualityLabel:        preset.Label,
		Width:               preset.Width,
		Height:              preset.Height,
		BitrateKbps:         preset.BitrateKbps,
		VideoCodec:          preset.VideoCodec,
		AudioCodec:          &preset.AudioCodec,
		PlaylistURL:         playlistURL,
		TotalSizeBytes:      totalSize,
		SegmentDurationMs:   config.AppConfig.VideoChunkDurationMs,
		TotalSegments:       numChunks,
		Status:              "completed",
		EncodingCompletedAt: &now,
	}

	return variant, nil
}

// generateDASHManifest creates a master DASH manifest (.mpd) for all quality variants
func generateDASHManifest(ctx context.Context, videoID uuid.UUID, variants []*models.VideoVariant, workDir string, info *VideoInfo) (string, error) {
	// For now, we'll use FFmpeg's generated manifests for each variant
	// In production, you might want to generate a custom MPD that references all variants

	// Upload the manifest from the highest quality variant as the master
	if len(variants) == 0 {
		return "", fmt.Errorf("no variants to create manifest from")
	}

	manifestBucketPath := fmt.Sprintf("manifests/%s/master.mpd", videoID.String())

	// For a proper implementation, you'd generate a multi-variant MPD here
	// For now, returning the bucket path where it should be stored
	return GetBucketURL(manifestBucketPath), nil
}

// ChunkVideoForStreaming is a complete pipeline function that:
// 1. Takes a raw video from the bucket's "raw" folder
// 2. Compresses it (optional)
// 3. Processes it into DASH format with multiple qualities
// 4. Stores chunks in the bucket's "chunks" folder
// 5. Returns the video variants and manifest URL
func ChunkVideoForStreaming(ctx context.Context, videoID uuid.UUID, rawFileName string, compress bool) ([]*models.VideoVariant, string, error) {
	// Download raw video from bucket
	rawBucketPath := fmt.Sprintf("raw/%s", rawFileName)
	tempRawPath := filepath.Join(os.TempDir(), "fflames-raw", rawFileName)

	if err := os.MkdirAll(filepath.Dir(tempRawPath), 0755); err != nil {
		return nil, "", fmt.Errorf("failed to create temp directory: %w", err)
	}
	defer os.Remove(tempRawPath) // Clean up

	if err := DownloadFromBucket(ctx, rawBucketPath, tempRawPath); err != nil {
		return nil, "", fmt.Errorf("failed to download raw video: %w", err)
	}

	// Compress if requested
	processPath := tempRawPath
	if compress {
		compressedPath := filepath.Join(os.TempDir(), "fflames-compressed", fmt.Sprintf("compressed_%s", rawFileName))
		if err := os.MkdirAll(filepath.Dir(compressedPath), 0755); err != nil {
			return nil, "", fmt.Errorf("failed to create compressed directory: %w", err)
		}
		defer os.Remove(compressedPath)

		if err := CompressVideo(tempRawPath, compressedPath, false); err != nil {
			return nil, "", fmt.Errorf("failed to compress video: %w", err)
		}
		processPath = compressedPath
	}

	// Process into DASH format
	variants, manifestURL, err := ProcessVideoForDASH(ctx, videoID, processPath)
	if err != nil {
		return nil, "", fmt.Errorf("failed to process video for DASH: %w", err)
	}

	return variants, manifestURL, nil
}

// GetSupportedVideoFormats returns a list of supported video formats
func GetSupportedVideoFormats() []string {
	return []string{".mp4", ".mov", ".avi", ".webm"}
}

// IsVideoFormatSupported checks if a file extension is supported
func IsVideoFormatSupported(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	for _, supported := range GetSupportedVideoFormats() {
		if ext == supported {
			return true
		}
	}
	return false
}
