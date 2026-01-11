package routes

import (
	"fflames-server/controllers"
	"net/http"
)

// SetupDASHRoutes registers all DASH video streaming and upload related routes
func SetupDASHRoutes(mux *http.ServeMux) {
	dashController := controllers.NewDASHController()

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
	HandleGet(mux, "/dash/serve", dashController.ServeVideo)

	// UploadVideo endpoint
	// @route   POST /api/upload/video
	// @desc    Handles video file upload with optional compression and async processing
	// @body    video {file} - Video file (.mp4, .mov, .avi, .webm) (required, max 500MB)
	// @body    user_id {string} - UUID of the user uploading (required)
	// @body    compress {string} - Enable compression ("true"|"false") (required)
	// @body    caption {string} - Video caption/description (optional)
	// @returns {object} Upload ID and video ID for tracking
	// @note    Returns immediately (202 Accepted) and processes video asynchronously
	//          Use /api/upload/progress with the upload_id to track progress
	HandlePost(mux, "/api/upload/video", dashController.UploadVideo)

	// UploadProgress endpoint
	// @route   GET /api/upload/progress
	// @desc    Server-Sent Events (SSE) stream for real-time upload/processing progress
	// @query   upload_id {string} - Upload ID from UploadVideo response (required)
	// @returns {stream} SSE stream with progress updates
	// @events  data: {upload_id, stage, progress, message, current_quality?, bytes_processed?, total_bytes?}
	// @stages  uploading → compressing → encoding → uploading_chunks → completed|failed
	// @note    Connection auto-closes on completion or failure
	//          Keep-alive comments sent every 30 seconds
	HandleGet(mux, "/api/upload/progress", dashController.UploadProgress)
}
