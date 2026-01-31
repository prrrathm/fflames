package tracking

import (
	trackingconsts "fflames-server/consts/tracking"
	trackingctrl "fflames-server/controllers/tracking"
	"fflames-server/routes/helpers"
	trackingvalidator "fflames-server/validators/tracking"
	"net/http"
)

func SetupRoutes(mux *http.ServeMux) {
	controller := trackingctrl.NewController()

	/**
	 * Initialize Session
	 * @route POST /api/tracking/session
	 * @description Registers a new session or updates an existing one.
	 *              Called by the frontend when a user first visits the site.
	 * @param {Object} body - Request body
	 * @param {string} body.session_id - Client-generated session ID (format: SESSION-YYYYMMDD-HHMMSS-xxxxxxxx)
	 * @param {string} body.first_page_url - The first page the user visited
	 * @param {string} [body.referrer] - The referrer URL
	 * @param {string} [body.utm_source] - UTM source parameter
	 * @param {string} [body.utm_medium] - UTM medium parameter
	 * @param {string} [body.utm_campaign] - UTM campaign parameter
	 * @param {Object} [body.metadata] - Additional metadata
	 * @returns {Object} 200 - Session initialized successfully
	 * @returns {string} 400 - Invalid request
	 * @example
	 * fetch('/api/tracking/session', {
	 *   method: 'POST',
	 *   headers: {
	 *     'Content-Type': 'application/json',
	 *     'X-Session-ID': 'SESSION-20260131-120000-a1b2c3d4'
	 *   },
	 *   body: JSON.stringify({
	 *     session_id: 'SESSION-20260131-120000-a1b2c3d4',
	 *     first_page_url: '/home',
	 *     referrer: 'https://google.com'
	 *   })
	 * })
	 */
	helpers.HandlePost(mux, trackingconsts.InitSessionPath, controller.InitSession, trackingvalidator.ValidateInitSession())

	/**
	 * Track Single Event
	 * @route POST /api/tracking/event
	 * @description Tracks a single event (page view, click, etc.)
	 * @param {Object} body - Request body
	 * @param {string} body.session_id - Session ID
	 * @param {string} body.event_name - Event name (e.g., 'page_view', 'button_click')
	 * @param {string} body.event_category - Event category ('navigation', 'engagement', 'conversion', 'error', 'system')
	 * @param {string} body.page_url - Current page URL
	 * @param {string} [body.page_title] - Page title
	 * @param {string} [body.element_id] - Element ID (for click events)
	 * @param {string} [body.element_class] - Element class (for click events)
	 * @param {Object} [body.properties] - Additional event properties
	 * @returns {Object} 200 - Event tracked successfully
	 * @returns {string} 400 - Invalid request
	 * @example
	 * fetch('/api/tracking/event', {
	 *   method: 'POST',
	 *   headers: {
	 *     'Content-Type': 'application/json',
	 *     'X-Session-ID': 'SESSION-20260131-120000-a1b2c3d4'
	 *   },
	 *   body: JSON.stringify({
	 *     session_id: 'SESSION-20260131-120000-a1b2c3d4',
	 *     event_name: 'page_view',
	 *     event_category: 'navigation',
	 *     page_url: '/videos/123',
	 *     page_title: 'Watch Video'
	 *   })
	 * })
	 */
	helpers.HandlePost(mux, trackingconsts.TrackEventPath, controller.TrackEvent, trackingvalidator.ValidateTrackEvent())

	/**
	 * Track Batch Events
	 * @route POST /api/tracking/events
	 * @description Tracks multiple events at once (useful for buffered events)
	 * @param {Object} body - Request body
	 * @param {string} body.session_id - Session ID
	 * @param {Array} body.events - Array of events (max 100)
	 * @param {string} body.events[].event_name - Event name
	 * @param {string} body.events[].event_category - Event category
	 * @param {string} body.events[].page_url - Page URL
	 * @param {string} [body.events[].page_title] - Page title
	 * @param {string} [body.events[].element_id] - Element ID
	 * @param {string} [body.events[].element_class] - Element class
	 * @param {Object} [body.events[].properties] - Event properties
	 * @param {number} [body.events[].timestamp] - Unix timestamp in milliseconds
	 * @returns {Object} 200 - Events tracked successfully
	 * @returns {string} 400 - Invalid request
	 */
	helpers.HandlePost(mux, trackingconsts.TrackBatchPath, controller.TrackBatch, trackingvalidator.ValidateTrackBatch())
}
