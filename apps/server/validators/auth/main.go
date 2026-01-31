package auth

import (
	"encoding/json"
	"errors"
	authdto "fflames-server/dto/auth"
	"fflames-server/routes/helpers"
	"net/http"
)

// ValidateSendOTP returns a middleware that validates the SendOTP request body
// and stores the result in the request context.
func ValidateSendOTP() helpers.Middleware {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			phone, err := validateSendOTPRequest(r)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			ctx := authdto.SetSendOTPData(r.Context(), &authdto.SendOTPData{Phone: phone})
			next(w, r.WithContext(ctx))
		}
	}
}

// ValidateVerifyOTP returns a middleware that validates the VerifyOTP request body
// and stores the result in the request context.
func ValidateVerifyOTP() helpers.Middleware {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			phone, otp, err := validateVerifyOTPRequest(r)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			ctx := authdto.SetVerifyOTPData(r.Context(), &authdto.VerifyOTPData{Phone: phone, OTP: otp})
			next(w, r.WithContext(ctx))
		}
	}
}

func validateSendOTPRequest(r *http.Request) (phone string, err error) {
	var req struct {
		Phone string `json:"phone"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return "", errors.New("Invalid Request")
	}

	if req.Phone == "" {
		return "", errors.New("Invalid Phone Number")
	}

	if len(req.Phone) < 10 || req.Phone[0] < '6' || req.Phone[0] > '9' {
		return "", errors.New("Invalid Phone Number")
	}

	return req.Phone, nil
}

func validateVerifyOTPRequest(r *http.Request) (phone string, otp int64, err error) {
	var req struct {
		OTP   int64  `json:"otp"`
		Phone string `json:"phone"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return "", 0, errors.New("Bad Request")
	}

	if req.OTP == 0 {
		return "", 0, errors.New("OTP is required")
	}

	if req.OTP < 1000 || req.OTP > 9999 {
		return "", 0, errors.New("Invalid OTP")
	}

	return req.Phone, req.OTP, nil
}
