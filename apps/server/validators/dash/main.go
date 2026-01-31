package dash

import (
	"errors"
	dashdto "fflames-server/dto/dash"
	"fflames-server/routes/helpers"
	"fflames-server/utils"
	"fmt"
	"mime/multipart"
	"net/http"

	"github.com/google/uuid"
)

// ValidateServeVideo returns a middleware that validates the ServeVideo query params
// and stores the result in the request context.
func ValidateServeVideo() helpers.Middleware {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			videoID, quality, err := validateServeVideoRequest(r)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			ctx := dashdto.SetServeVideoData(r.Context(), &dashdto.ServeVideoData{VideoID: videoID, Quality: quality})
			next(w, r.WithContext(ctx))
		}
	}
}

// ValidateUploadVideo returns a middleware that validates the UploadVideo multipart form
// and stores the result in the request context.
func ValidateUploadVideo() helpers.Middleware {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			file, header, compress, caption, err := validateUploadVideoRequest(r)
			if err != nil {
				status := http.StatusBadRequest
				if err.Error() == "Unauthorized: authID cookie required" {
					status = http.StatusUnauthorized
				}
				http.Error(w, err.Error(), status)
				return
			}
			ctx := dashdto.SetUploadVideoData(r.Context(), &dashdto.UploadVideoData{
				File:     file,
				Header:   header,
				Compress: compress,
				Caption:  caption,
			})
			next(w, r.WithContext(ctx))
		}
	}
}

// ValidateUploadProgress returns a middleware that validates the UploadProgress query params
// and stores the result in the request context.
func ValidateUploadProgress() helpers.Middleware {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			uploadID, err := validateUploadProgressRequest(r)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			ctx := dashdto.SetUploadProgressData(r.Context(), &dashdto.UploadProgressData{UploadID: uploadID})
			next(w, r.WithContext(ctx))
		}
	}
}

func validateServeVideoRequest(r *http.Request) (videoID uuid.UUID, quality string, err error) {
	videoIDStr := r.URL.Query().Get("video_id")
	if videoIDStr == "" {
		return uuid.Nil, "", errors.New("video_id is required")
	}

	videoID, err = uuid.Parse(videoIDStr)
	if err != nil {
		return uuid.Nil, "", errors.New("Invalid video_id")
	}

	quality = r.URL.Query().Get("quality")
	return videoID, quality, nil
}

func validateUploadVideoRequest(r *http.Request) (file multipart.File, header *multipart.FileHeader, compress bool, caption string, err error) {
	if err := r.ParseMultipartForm(500 << 20); err != nil {
		return nil, nil, false, "", errors.New("Failed to parse form")
	}

	authCookie, err := r.Cookie("authID")
	if err != nil || authCookie.Value == "" {
		return nil, nil, false, "", errors.New("Unauthorized: authID cookie required")
	}

	file, header, err = r.FormFile("video")
	if err != nil {
		return nil, nil, false, "", errors.New("video file is required")
	}

	if !utils.IsVideoFormatSupported(header.Filename) {
		file.Close()
		return nil, nil, false, "", fmt.Errorf("Unsupported video format. Supported: %v", utils.GetSupportedVideoFormats())
	}

	compress = r.FormValue("compress") == "true"
	caption = r.FormValue("caption")

	return file, header, compress, caption, nil
}

func validateUploadProgressRequest(r *http.Request) (uploadID string, err error) {
	uploadID = r.URL.Query().Get("upload_id")
	if uploadID == "" {
		return "", errors.New("upload_id is required")
	}
	return uploadID, nil
}
