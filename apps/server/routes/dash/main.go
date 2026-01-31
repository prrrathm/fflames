package dash

import (
	dashconsts "fflames-server/consts/dash"
	dashctrl "fflames-server/controllers/dash"
	"fflames-server/routes/helpers"
	dashvalidator "fflames-server/validators/dash"
	"net/http"
)

// SetupRoutes registers all DASH video streaming and upload related routes
func SetupRoutes(mux *http.ServeMux) {
	dashController := dashctrl.NewController()

	// ServeVideo endpoint
	// @route   GET /dash/serve
	// @desc    Serves DASH-MPEG video content with adaptive quality selection
	// @query   video_id {string} - UUID of the video to serve (required)
	// @query   quality {string} - Specific quality variant (360p|480p|720p|1080p) (optional)
	// @returns {object} Video metadata with manifest URL and available qualities
	// @note    If quality is omitted, automatically selects best quality based on:
	//          - Downlink header (Network Information API)
	//          - Save-Data header (data saver mode)
	//          - Defaults to 720p or highest available
	helpers.HandleGet(mux, dashconsts.ServeVideoPath, dashController.ServeVideo, dashvalidator.ValidateServeVideo())

	// UploadVideo endpoint
	// @route   POST /api/upload/video
	// @desc    Handles video file upload with optional compression and async processing
	// @auth    Requires authID cookie (set during login/OTP verification)
	// @body    video {file} - Video file (.mp4, .mov, .avi, .webm) (required, max 500MB)
	// @body    compress {string} - Enable compression ("true"|"false") (required)
	// @body    caption {string} - Video caption/description (optional)
	// @returns {object} Upload ID and video ID for tracking
	// @note    Returns immediately (202 Accepted) and processes video asynchronously
	//          Use /api/upload/progress with the upload_id to track progress
	//          User ID is automatically extracted from the authID cookie via Redis
	helpers.HandlePost(mux, dashconsts.UploadVideoPath, dashController.UploadVideo, dashvalidator.ValidateUploadVideo())

	// UploadProgress endpoint
	// @route   GET /api/upload/progress
	// @desc    Server-Sent Events (SSE) stream for real-time upload/processing progress
	// @query   upload_id {string} - Upload ID from UploadVideo response (required)
	// @returns {stream} SSE stream with progress updates
	// @events  data: {upload_id, stage, progress, message, current_quality?, bytes_processed?, total_bytes?}
	// @stages  uploading → compressing → encoding → uploading_chunks → completed|failed
	// @note    Connection auto-closes on completion or failure
	//          Keep-alive comments sent every 30 seconds
	helpers.HandleGet(mux, dashconsts.UploadProgressPath, dashController.UploadProgress, dashvalidator.ValidateUploadProgress())
}
