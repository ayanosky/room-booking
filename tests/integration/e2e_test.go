package integration

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Scenario 1: Admin creates room → creates schedule → user creates booking
func TestE2E_CreateRoomScheduleBooking(t *testing.T) {
	srv, cleanup := newTestServer(t)
	defer cleanup()

	adminToken := getToken(t, srv, "admin")
	userToken := getToken(t, srv, "user")

	// Step 1: Admin creates a room
	resp := post(t, srv, "/rooms/create", map[string]interface{}{
		"name":        "Conference Room Alpha",
		"description": "Main meeting room",
		"capacity":    10,
	}, adminToken)
	assertStatusCode(t, resp, http.StatusCreated)

	var roomBody struct {
		Room struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"room"`
	}
	decodeBody(t, resp, &roomBody)
	require.NotEmpty(t, roomBody.Room.ID)
	assert.Equal(t, "Conference Room Alpha", roomBody.Room.Name)
	roomID := roomBody.Room.ID

	// Step 2: Admin creates schedule (Monday=1, 09:00-11:00)
	resp = post(t, srv, sprintf("/rooms/%s/schedule/create", roomID), map[string]interface{}{
		"daysOfWeek": []int{1}, // Monday
		"startTime":  "09:00",
		"endTime":    "11:00",
	}, adminToken)
	assertStatusCode(t, resp, http.StatusCreated)

	var schedBody struct {
		Schedule struct {
			ID        string `json:"id"`
			RoomID    string `json:"roomId"`
			StartTime string `json:"startTime"`
			EndTime   string `json:"endTime"`
		} `json:"schedule"`
	}
	decodeBody(t, resp, &schedBody)
	require.NotEmpty(t, schedBody.Schedule.ID)
	assert.Equal(t, roomID, schedBody.Schedule.RoomID)

	// Step 3: User lists available slots (Monday 2030-01-07)
	resp = get(t, srv, sprintf("/rooms/%s/slots/list?date=2030-01-07", roomID), userToken)
	assertStatusCode(t, resp, http.StatusOK)

	var slotsBody struct {
		Slots []struct {
			ID    string `json:"id"`
			Start string `json:"start"`
			End   string `json:"end"`
		} `json:"slots"`
	}
	decodeBody(t, resp, &slotsBody)
	// 09:00-11:00 = 4 slots of 30 min each
	require.Len(t, slotsBody.Slots, 4, "expected 4 slots for 09:00-11:00")
	slotID := slotsBody.Slots[0].ID

	// Step 4: User creates a booking on the first slot
	resp = post(t, srv, "/bookings/create", map[string]interface{}{
		"slotId": slotID,
	}, userToken)
	assertStatusCode(t, resp, http.StatusCreated)

	var bookingBody struct {
		Booking struct {
			ID     string `json:"id"`
			SlotID string `json:"slotId"`
			UserID string `json:"userId"`
			Status string `json:"status"`
		} `json:"booking"`
	}
	decodeBody(t, resp, &bookingBody)
	require.NotEmpty(t, bookingBody.Booking.ID)
	assert.Equal(t, slotID, bookingBody.Booking.SlotID)
	assert.Equal(t, "active", bookingBody.Booking.Status)

	// Step 5: Slot should no longer appear in available list
	resp = get(t, srv, sprintf("/rooms/%s/slots/list?date=2030-01-07", roomID), userToken)
	assertStatusCode(t, resp, http.StatusOK)
	var slotsBody2 struct {
		Slots []struct {
			ID string `json:"id"`
		} `json:"slots"`
	}
	decodeBody(t, resp, &slotsBody2)
	assert.Len(t, slotsBody2.Slots, 3, "booked slot should not appear in available list")

	// Step 6: User sees booking in /bookings/my
	resp = get(t, srv, "/bookings/my", userToken)
	assertStatusCode(t, resp, http.StatusOK)
	var myBookings struct {
		Bookings []struct {
			ID string `json:"id"`
		} `json:"bookings"`
	}
	decodeBody(t, resp, &myBookings)
	assert.Len(t, myBookings.Bookings, 1)

	// Step 7: Admin can see booking in list
	resp = get(t, srv, "/bookings/list", adminToken)
	assertStatusCode(t, resp, http.StatusOK)
	var allBookings struct {
		Bookings []struct {
			ID string `json:"id"`
		} `json:"bookings"`
		Pagination struct {
			Total int `json:"total"`
		} `json:"pagination"`
	}
	decodeBody(t, resp, &allBookings)
	assert.Equal(t, 1, allBookings.Pagination.Total)
}

// Scenario 2: User cancels booking (idempotent)
func TestE2E_CancelBooking(t *testing.T) {
	srv, cleanup := newTestServer(t)
	defer cleanup()

	adminToken := getToken(t, srv, "admin")
	userToken := getToken(t, srv, "user")

	// Create room + schedule
	resp := post(t, srv, "/rooms/create", map[string]interface{}{"name": "Beta Room"}, adminToken)
	assertStatusCode(t, resp, http.StatusCreated)
	var roomBody struct {
		Room struct {
			ID string `json:"id"`
		} `json:"room"`
	}
	decodeBody(t, resp, &roomBody)
	roomID := roomBody.Room.ID

	resp = post(t, srv, sprintf("/rooms/%s/schedule/create", roomID), map[string]interface{}{
		"daysOfWeek": []int{1},
		"startTime":  "09:00",
		"endTime":    "10:00",
	}, adminToken)
	assertStatusCode(t, resp, http.StatusCreated)

	// Get a slot
	resp = get(t, srv, sprintf("/rooms/%s/slots/list?date=2030-01-07", roomID), userToken)
	assertStatusCode(t, resp, http.StatusOK)
	var slotsBody struct {
		Slots []struct {
			ID string `json:"id"`
		} `json:"slots"`
	}
	decodeBody(t, resp, &slotsBody)
	require.NotEmpty(t, slotsBody.Slots)
	slotID := slotsBody.Slots[0].ID

	// Create booking
	resp = post(t, srv, "/bookings/create", map[string]interface{}{"slotId": slotID}, userToken)
	assertStatusCode(t, resp, http.StatusCreated)
	var bookingBody struct {
		Booking struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"booking"`
	}
	decodeBody(t, resp, &bookingBody)
	bookingID := bookingBody.Booking.ID

	// Cancel booking
	resp = post(t, srv, sprintf("/bookings/%s/cancel", bookingID), nil, userToken)
	assertStatusCode(t, resp, http.StatusOK)
	var cancelBody struct {
		Booking struct {
			Status string `json:"status"`
		} `json:"booking"`
	}
	decodeBody(t, resp, &cancelBody)
	assert.Equal(t, "cancelled", cancelBody.Booking.Status)

	// Slot is available again
	resp = get(t, srv, sprintf("/rooms/%s/slots/list?date=2030-01-07", roomID), userToken)
	assertStatusCode(t, resp, http.StatusOK)
	var slotsBody2 struct {
		Slots []struct {
			ID string `json:"id"`
		} `json:"slots"`
	}
	decodeBody(t, resp, &slotsBody2)
	assert.Len(t, slotsBody2.Slots, 2, "cancelled slot should be available again")

	// Cancel again → idempotent, 200 returned
	resp = post(t, srv, sprintf("/bookings/%s/cancel", bookingID), nil, userToken)
	assertStatusCode(t, resp, http.StatusOK)
	decodeBody(t, resp, &cancelBody)
	assert.Equal(t, "cancelled", cancelBody.Booking.Status)
}

// Additional: duplicate schedule returns 409
func TestE2E_DuplicateSchedule(t *testing.T) {
	srv, cleanup := newTestServer(t)
	defer cleanup()

	adminToken := getToken(t, srv, "admin")

	resp := post(t, srv, "/rooms/create", map[string]interface{}{"name": "Gamma Room"}, adminToken)
	assertStatusCode(t, resp, http.StatusCreated)
	var rb struct {
		Room struct {
			ID string `json:"id"`
		} `json:"room"`
	}
	decodeBody(t, resp, &rb)
	roomID := rb.Room.ID

	schedPayload := map[string]interface{}{
		"daysOfWeek": []int{1},
		"startTime":  "09:00",
		"endTime":    "10:00",
	}
	resp = post(t, srv, sprintf("/rooms/%s/schedule/create", roomID), schedPayload, adminToken)
	assertStatusCode(t, resp, http.StatusCreated)

	resp = post(t, srv, sprintf("/rooms/%s/schedule/create", roomID), schedPayload, adminToken)
	assertStatusCode(t, resp, http.StatusConflict)
}

// Admin cannot create booking
func TestE2E_AdminCannotBook(t *testing.T) {
	srv, cleanup := newTestServer(t)
	defer cleanup()

	adminToken := getToken(t, srv, "admin")

	resp := post(t, srv, "/rooms/create", map[string]interface{}{"name": "Delta Room"}, adminToken)
	assertStatusCode(t, resp, http.StatusCreated)
	var rb struct {
		Room struct {
			ID string `json:"id"`
		} `json:"room"`
	}
	decodeBody(t, resp, &rb)
	roomID := rb.Room.ID

	resp = post(t, srv, sprintf("/rooms/%s/schedule/create", roomID), map[string]interface{}{
		"daysOfWeek": []int{1},
		"startTime":  "09:00",
		"endTime":    "10:00",
	}, adminToken)
	assertStatusCode(t, resp, http.StatusCreated)

	resp = get(t, srv, sprintf("/rooms/%s/slots/list?date=2030-01-07", roomID), adminToken)
	assertStatusCode(t, resp, http.StatusOK)
	var slotsBody struct {
		Slots []struct {
			ID string `json:"id"`
		} `json:"slots"`
	}
	decodeBody(t, resp, &slotsBody)
	require.NotEmpty(t, slotsBody.Slots)

	resp = post(t, srv, "/bookings/create", map[string]interface{}{"slotId": slotsBody.Slots[0].ID}, adminToken)
	assertStatusCode(t, resp, http.StatusForbidden)
}

// Double booking returns 409
func TestE2E_DoubleBooking(t *testing.T) {
	srv, cleanup := newTestServer(t)
	defer cleanup()

	adminToken := getToken(t, srv, "admin")
	userToken := getToken(t, srv, "user")

	resp := post(t, srv, "/rooms/create", map[string]interface{}{"name": "Epsilon Room"}, adminToken)
	assertStatusCode(t, resp, http.StatusCreated)
	var rb struct {
		Room struct {
			ID string `json:"id"`
		} `json:"room"`
	}
	decodeBody(t, resp, &rb)
	roomID := rb.Room.ID

	resp = post(t, srv, sprintf("/rooms/%s/schedule/create", roomID), map[string]interface{}{
		"daysOfWeek": []int{1},
		"startTime":  "09:00",
		"endTime":    "10:00",
	}, adminToken)
	assertStatusCode(t, resp, http.StatusCreated)

	resp = get(t, srv, sprintf("/rooms/%s/slots/list?date=2030-01-07", roomID), userToken)
	assertStatusCode(t, resp, http.StatusOK)
	var slotsBody struct {
		Slots []struct {
			ID string `json:"id"`
		} `json:"slots"`
	}
	decodeBody(t, resp, &slotsBody)
	require.NotEmpty(t, slotsBody.Slots)
	slotID := slotsBody.Slots[0].ID

	// First booking
	resp = post(t, srv, "/bookings/create", map[string]interface{}{"slotId": slotID}, userToken)
	assertStatusCode(t, resp, http.StatusCreated)

	// Second booking on the same slot
	resp = post(t, srv, "/bookings/create", map[string]interface{}{"slotId": slotID}, userToken)
	assertStatusCode(t, resp, http.StatusConflict)
}

// Scenario: register → login → use token to list rooms
func TestE2E_RegisterAndLogin(t *testing.T) {
	srv, cleanup := newTestServer(t)
	defer cleanup()

	// Step 1: Register a new user
	resp := post(t, srv, "/register", map[string]interface{}{
		"email":    "testuser@example.com",
		"password": "securepassword1",
		"role":     "user",
	}, "")
	assertStatusCode(t, resp, http.StatusCreated)

	var regBody struct {
		User struct {
			ID    string `json:"id"`
			Email string `json:"email"`
			Role  string `json:"role"`
		} `json:"user"`
	}
	decodeBody(t, resp, &regBody)
	assert.Equal(t, "testuser@example.com", regBody.User.Email)
	assert.Equal(t, "user", regBody.User.Role)
	assert.NotEmpty(t, regBody.User.ID)

	// Step 2: Login with the new credentials
	resp = post(t, srv, "/login", map[string]interface{}{
		"email":    "testuser@example.com",
		"password": "securepassword1",
	}, "")
	assertStatusCode(t, resp, http.StatusOK)

	var loginBody struct {
		Token string `json:"token"`
	}
	decodeBody(t, resp, &loginBody)
	require.NotEmpty(t, loginBody.Token)

	// Step 3: Use the token to access a protected endpoint
	resp = get(t, srv, "/rooms/list", loginBody.Token)
	assertStatusCode(t, resp, http.StatusOK)
}

func TestE2E_Register_DuplicateEmail(t *testing.T) {
	srv, cleanup := newTestServer(t)
	defer cleanup()

	payload := map[string]interface{}{
		"email":    "dup@example.com",
		"password": "securepassword1",
		"role":     "user",
	}

	resp := post(t, srv, "/register", payload, "")
	assertStatusCode(t, resp, http.StatusCreated)

	// Second registration with the same email must return 400
	resp = post(t, srv, "/register", payload, "")
	assertStatusCode(t, resp, http.StatusBadRequest)
}

func TestE2E_Login_WrongPassword(t *testing.T) {
	srv, cleanup := newTestServer(t)
	defer cleanup()

	resp := post(t, srv, "/register", map[string]interface{}{
		"email":    "wrong@example.com",
		"password": "correctpassword",
		"role":     "user",
	}, "")
	assertStatusCode(t, resp, http.StatusCreated)

	resp = post(t, srv, "/login", map[string]interface{}{
		"email":    "wrong@example.com",
		"password": "wrongpassword",
	}, "")
	assertStatusCode(t, resp, http.StatusUnauthorized)
}

// Scenario: booking with createConferenceLink=true returns a conference link
func TestE2E_BookingWithConferenceLink(t *testing.T) {
	srv, cleanup := newTestServer(t)
	defer cleanup()

	adminToken := getToken(t, srv, "admin")
	userToken := getToken(t, srv, "user")

	// Setup: room + schedule
	resp := post(t, srv, "/rooms/create", map[string]interface{}{"name": "Conf Room"}, adminToken)
	assertStatusCode(t, resp, http.StatusCreated)
	var rb struct {
		Room struct {
			ID string `json:"id"`
		} `json:"room"`
	}
	decodeBody(t, resp, &rb)
	roomID := rb.Room.ID

	resp = post(t, srv, sprintf("/rooms/%s/schedule/create", roomID), map[string]interface{}{
		"daysOfWeek": []int{1}, "startTime": "09:00", "endTime": "10:00",
	}, adminToken)
	assertStatusCode(t, resp, http.StatusCreated)

	// Get a slot
	resp = get(t, srv, sprintf("/rooms/%s/slots/list?date=2030-01-07", roomID), userToken)
	assertStatusCode(t, resp, http.StatusOK)
	var slotsBody struct {
		Slots []struct {
			ID string `json:"id"`
		} `json:"slots"`
	}
	decodeBody(t, resp, &slotsBody)
	require.NotEmpty(t, slotsBody.Slots)

	// Create booking WITH conference link
	resp = post(t, srv, "/bookings/create", map[string]interface{}{
		"slotId":               slotsBody.Slots[0].ID,
		"createConferenceLink": true,
	}, userToken)
	assertStatusCode(t, resp, http.StatusCreated)

	var bookingBody struct {
		Booking struct {
			ID             string  `json:"id"`
			Status         string  `json:"status"`
			ConferenceLink *string `json:"conferenceLink"`
		} `json:"booking"`
	}
	decodeBody(t, resp, &bookingBody)
	assert.Equal(t, "active", bookingBody.Booking.Status)
	// Mock conference service (FailureRate=0) must always return a link
	require.NotNil(t, bookingBody.Booking.ConferenceLink, "conference link should be present")
	assert.Contains(t, *bookingBody.Booking.ConferenceLink, "https://meet.example.com/conf-")
}

// Scenario: booking without createConferenceLink returns no link
func TestE2E_BookingWithoutConferenceLink(t *testing.T) {
	srv, cleanup := newTestServer(t)
	defer cleanup()

	adminToken := getToken(t, srv, "admin")
	userToken := getToken(t, srv, "user")

	resp := post(t, srv, "/rooms/create", map[string]interface{}{"name": "No Conf Room"}, adminToken)
	assertStatusCode(t, resp, http.StatusCreated)
	var rb struct {
		Room struct {
			ID string `json:"id"`
		} `json:"room"`
	}
	decodeBody(t, resp, &rb)
	roomID := rb.Room.ID

	resp = post(t, srv, sprintf("/rooms/%s/schedule/create", roomID), map[string]interface{}{
		"daysOfWeek": []int{1}, "startTime": "09:00", "endTime": "10:00",
	}, adminToken)
	assertStatusCode(t, resp, http.StatusCreated)

	resp = get(t, srv, sprintf("/rooms/%s/slots/list?date=2030-01-07", roomID), userToken)
	assertStatusCode(t, resp, http.StatusOK)
	var slotsBody struct {
		Slots []struct {
			ID string `json:"id"`
		} `json:"slots"`
	}
	decodeBody(t, resp, &slotsBody)
	require.NotEmpty(t, slotsBody.Slots)

	// Create booking WITHOUT conference link
	resp = post(t, srv, "/bookings/create", map[string]interface{}{
		"slotId":               slotsBody.Slots[0].ID,
		"createConferenceLink": false,
	}, userToken)
	assertStatusCode(t, resp, http.StatusCreated)

	var bookingBody struct {
		Booking struct {
			ConferenceLink *string `json:"conferenceLink"`
		} `json:"booking"`
	}
	decodeBody(t, resp, &bookingBody)
	assert.Nil(t, bookingBody.Booking.ConferenceLink)
}
