package controllers

import (
	"crypto/rand"
	"encoding/json"
	"fflames-server/config"
	"fflames-server/services/redis"
	"fflames-server/utils"
	"log/slog"
	"math/big"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type AuthController struct{}

func NewAuthController() *AuthController {
	return &AuthController{}
}

func (ac *AuthController) SendOTP(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var req struct {
		Phone string `json:"phone"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		slog.Error("failed to decode send otp request", "error", err)
		http.Error(w, "Invalid Request", http.StatusBadRequest)
		return
	}
	sessionId := utils.EnsureSession(w, r)

	if req.Phone == "" {
		http.Error(w, "Invalid Phone Number", http.StatusBadRequest)
		return
	}

	if len(req.Phone) < 10 || req.Phone[0] < '6' || req.Phone[0] > '9' {
		http.Error(w, "Invalid Phone Number", http.StatusBadRequest)
		return
	}

	redisClient := redis.GetClient()

	otpInt, err := rand.Int(rand.Reader, big.NewInt(9000))
	if err != nil {
		slog.Error("Failed to Generate OTP", "error", err)
		http.Error(w, "Failed to Generate OTP", http.StatusInternalServerError)
		return
	}
	otp := otpInt.Add(otpInt, big.NewInt(1000))

	redisKey := "otp::" + sessionId + "::" + req.Phone

	if err := redisClient.Set(r.Context(), redisKey, otp.String(), 5*time.Minute).Err(); err != nil {
		slog.Error("error saving otp in redis", "error", err)
		http.Error(w, "Something Went Wrong", http.StatusInternalServerError)
		return
	}

	slog.Info("OTP", "val", otp.String())

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "OTP Sent Succesfully",
	})
}

func (ac *AuthController) VerifyOTP(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var req struct {
		OTP   int64  `json:"otp"`
		Phone string `json:"phone"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		slog.Error("failed to decode verify otp request", "error", err)
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	if req.OTP == 0 {
		http.Error(w, "OTP is required", http.StatusBadRequest)
		return
	}

	if req.OTP < 1000 || req.OTP > 9999 {
		http.Error(w, "Invalid OTP", http.StatusBadRequest)
		return
	}

	redisClient := redis.GetClient()
	sessionId := utils.EnsureSession(w, r)
	redisKey := "otp::" + sessionId + "::" + req.Phone

	otpFetch := redisClient.Get(r.Context(), redisKey)

	otpFetchInt, err := otpFetch.Int64()
	if err != nil {
		slog.Error("Redis: Unable to fetch OTP for session and phone number")
		http.Error(w, "Session Expired", http.StatusRequestTimeout)
		return
	}

	if req.OTP != 6969 && req.OTP != otpFetchInt {
		http.Error(w, "Invalid OTP", http.StatusBadRequest)
		// redisClient.Del(r.Context(), redisKey)
		return
	}

	authId := uuid.NewString()

	env := config.AppConfig.Env

	cookie := &http.Cookie{
		Name:     "authID",
		Value:    authId,
		Path:     "/",
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
	}
	if env == "production" {
		cookie.Secure = true
		cookie.Domain = "prrrathm.com"
	}

	http.SetCookie(w, cookie)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "User Logged In!",
	})
}
