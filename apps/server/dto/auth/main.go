package auth

import "context"

type contextKey string

const (
	sendOTPKey   contextKey = "sendOTPData"
	verifyOTPKey contextKey = "verifyOTPData"
)

type SendOTPData struct {
	Phone string
}

type VerifyOTPData struct {
	Phone string
	OTP   int64
}

type SendOTPResponse struct {
	Message string `json:"message"`
}

type VerifyOTPResponse struct {
	Message string `json:"message"`
	UserID  string `json:"user_id"`
}

// SetSendOTPData stores validated SendOTP data in the context.
func SetSendOTPData(ctx context.Context, data *SendOTPData) context.Context {
	return context.WithValue(ctx, sendOTPKey, data)
}

// GetSendOTPData retrieves validated SendOTP data from the request context.
func GetSendOTPData(ctx context.Context) *SendOTPData {
	data, _ := ctx.Value(sendOTPKey).(*SendOTPData)
	return data
}

// SetVerifyOTPData stores validated VerifyOTP data in the context.
func SetVerifyOTPData(ctx context.Context, data *VerifyOTPData) context.Context {
	return context.WithValue(ctx, verifyOTPKey, data)
}

// GetVerifyOTPData retrieves validated VerifyOTP data from the request context.
func GetVerifyOTPData(ctx context.Context) *VerifyOTPData {
	data, _ := ctx.Value(verifyOTPKey).(*VerifyOTPData)
	return data
}
