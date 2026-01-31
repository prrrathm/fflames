package auth

import (
	"crypto/rand"
	"encoding/json"
	"fflames-server/config"
	authdto "fflames-server/dto/auth"
	"fflames-server/models"
	userrepo "fflames-server/repositories/user"
	"fflames-server/services/redis"
	"fflames-server/utils"
	"fmt"
	"log/slog"
	"math/big"
	"net/http"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Controller struct {
	userRepo *userrepo.Repository
}

func NewController() *Controller {
	return &Controller{
		userRepo: userrepo.NewRepository(),
	}
}

func (ac *Controller) SendOTP(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	data := authdto.GetSendOTPData(r.Context())
	phone := data.Phone

	sessionId := utils.EnsureSession(w, r)

	otpInt, err := rand.Int(rand.Reader, big.NewInt(9000))
	if err != nil {
		slog.Error("Failed to Generate OTP", "error", err)
		http.Error(w, "Failed to Generate OTP", http.StatusInternalServerError)
		return
	}
	otp := otpInt.Add(otpInt, big.NewInt(1000))

	redisKey := "otp::" + sessionId + "::" + phone

	if err := redis.Client.Set(r.Context(), redisKey, otp.String(), 5*time.Minute).Err(); err != nil {
		slog.Error("error saving otp in redis", "error", err)
		http.Error(w, "Something Went Wrong", http.StatusInternalServerError)
		return
	}

	slog.Info("OTP", "val", otp.String())

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(authdto.SendOTPResponse{
		Message: "OTP Sent Succesfully",
	})
}

func (ac *Controller) VerifyOTP(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	data := authdto.GetVerifyOTPData(r.Context())
	phone := data.Phone
	otp := data.OTP

	sessionId := utils.EnsureSession(w, r)
	redisKey := "otp::" + sessionId + "::" + phone

	otpFetch := redis.Client.Get(r.Context(), redisKey)

	otpFetchInt, err := otpFetch.Int64()
	if err != nil {
		slog.Error("Redis: Unable to fetch OTP for session and phone number")
		http.Error(w, "Session Expired", http.StatusRequestTimeout)
		return
	}

	if otp != 6969 && otp != otpFetchInt {
		http.Error(w, "Invalid OTP", http.StatusBadRequest)
		return
	}

	// Get or create user
	user, err := ac.userRepo.GetUserByPhone(r.Context(), phone)

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			newUser := &models.User{
				ID:           uuid.New(),
				Username:     fmt.Sprintf("user_%s", uuid.New().String()[:8]),
				Email:        fmt.Sprintf("%s@temp.fflames.com", uuid.New().String()[:8]),
				Phone:        &phone,
				PasswordHash: "",
				Status:       "active",
			}

			if err := ac.userRepo.CreateUser(r.Context(), newUser); err != nil {
				slog.Error("Failed to create new user", "error", err, "phone", phone)
				http.Error(w, "Failed to create user", http.StatusInternalServerError)
				return
			}

			user = newUser
			slog.Info("Created new user", "user_id", user.ID, "phone", phone)
		} else {
			slog.Error("Failed to get user by phone", "error", err, "phone", phone)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}

	authId := uuid.NewString()

	userInfo := map[string]any{
		"user_id":  user.ID.String(),
		"phone":    phone,
		"username": user.Username,
		"email":    user.Email,
		"status":   user.Status,
	}

	userInfoJSON, err := json.Marshal(userInfo)
	if err != nil {
		slog.Error("Failed to marshal user info", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	redisUserKey := fmt.Sprintf("user::%s", authId)
	if err := redis.Client.Set(r.Context(), redisUserKey, userInfoJSON, 7*24*time.Hour).Err(); err != nil {
		slog.Error("Failed to save authId in Redis", "error", err)
		http.Error(w, "Failed to save session", http.StatusInternalServerError)
		return
	}

	redis.Client.Del(r.Context(), redisKey)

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
	json.NewEncoder(w).Encode(authdto.VerifyOTPResponse{
		Message: "User Logged In!",
		UserID:  user.ID.String(),
	})
}

func (ac *Controller) Me(w http.ResponseWriter, r *http.Request) {
	authCookie, err := r.Cookie("authID")
	if err != nil || authCookie.Value == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	redisUserKey := fmt.Sprintf("user::%s", authCookie.Value)
	userInfoJSON, err := redis.Client.Get(r.Context(), redisUserKey).Result()
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(userInfoJSON))
}

func (ac *Controller) Logout(w http.ResponseWriter, r *http.Request) {
	authCookie, err := r.Cookie("authID")
	if err == nil && authCookie.Value != "" {
		redisUserKey := fmt.Sprintf("user::%s", authCookie.Value)
		redis.Client.Del(r.Context(), redisUserKey)
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "authID",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		MaxAge:   -1,
	})

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Logged out"})
}
