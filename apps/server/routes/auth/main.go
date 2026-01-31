package auth

import (
	authconsts "fflames-server/consts/auth"
	authctrl "fflames-server/controllers/auth"
	"fflames-server/routes/helpers"
	authvalidator "fflames-server/validators/auth"
	"net/http"
)

func SetupRoutes(mux *http.ServeMux) {
	authController := authctrl.NewController()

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
	 *     phone: '9876543210'
	 *   })
	 * })
	 */
	helpers.HandlePost(mux, authconsts.SendOTPPath, authController.SendOTP, authvalidator.ValidateSendOTP())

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
	helpers.HandlePost(mux, authconsts.VerifyOTPPath, authController.VerifyOTP, authvalidator.ValidateVerifyOTP())

	// Logout - clears auth cookie
	helpers.HandlePost(mux, authconsts.LogoutPath, authController.Logout)

	// Me - returns current user info
	helpers.HandleGet(mux, authconsts.MePath, authController.Me)
}
