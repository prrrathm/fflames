package routes

import (
	"fflames-server/controllers"
	"net/http"
)

func SetupAuthRoutes(mux *http.ServeMux) {
	authController := controllers.NewAuthController()

	/**
	 * Send OTP
	 * @route POST /api/sendOTP
	 * @param {Object} body - Request body
	 * @param {string} body.phone - Phone number (10 digits, must start with 6-9)
	 * @returns {void} 200 - OTP sent successfully
	 * @returns {string} 400 - Invalid phone number or invalid request
	 * @returns {string} 500 - Failed to generate OTP or save to Redis
	 * @example
	 * fetch('/api/sendOTP', {
	 *   method: 'POST',
	 *   headers: { 'Content-Type': 'application/json' },
	 *   body: JSON.stringify({
	 *     phone: '9876543210',
	 *     sessionId: 'abc123'
	 *   })
	 * })
	 */
	HandlePost(mux, "/api/sendOTP", authController.SendOTP)

	/**
	 * Verify OTP
	 * @route POST /api/verifyOTP
	 * @param {Object} body - Request body
	 * @param {string} body.phone - Phone number
	 * @param {string} body.otp - OTP code to verify
	 * @returns {Object} 200 - Verification successful with auth token
	 * @returns {string} 400 - Invalid OTP or invalid request
	 * @example
	 * fetch('/api/verifyOTP', {
	 *   method: 'POST',
	 *   headers: { 'Content-Type': 'application/json' },
	 *   body: JSON.stringify({
	 *     phone: '9876543210',
	 *     otp: '1234'
	 *   })
	 * })
	 */
	HandlePost(mux, "/api/verifyOTP", authController.VerifyOTP)
}
