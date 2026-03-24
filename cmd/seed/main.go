package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

var baseURL = "http://localhost:8080"

func main() {
	if u := os.Getenv("BASE_URL"); u != "" {
		baseURL = u
	}

	log.SetFlags(0)
	log.SetPrefix("  [seed] ")

	if err := healthCheck(); err != nil {
		log.Fatalf("✗ Service not reachable at %s — run 'make up' first\n  Error: %v", baseURL, err)
	}
	log.Println("✓ Service is healthy")

	adminToken := mustLogin("admin")
	userToken := mustLogin("user")
	log.Println("✓ Got admin and user tokens")

	seedUsers()
	log.Println("✓ Test users created (alice, bob — duplicates silently skipped)")

	rooms := seedRooms(adminToken)
	log.Printf("✓ Created %d rooms", len(rooms))

	seedSchedules(adminToken, rooms)
	log.Println("✓ Created schedules")

	seedBookings(userToken, rooms)
	log.Println("✓ Sample bookings created")

	fmt.Println()
	fmt.Println("  Seed complete. Tokens for manual testing:")
	fmt.Printf("  ADMIN_TOKEN=%s\n", adminToken)
	fmt.Printf("  USER_TOKEN= %s\n", userToken)
	fmt.Println()
	fmt.Printf("  curl -s %s/rooms/list -H \"Authorization: Bearer $USER_TOKEN\"\n", baseURL)
}

func request(method, path string, body interface{}, token string) (map[string]interface{}, int) {
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, baseURL+path, r)
	if err != nil {
		log.Fatalf("build request %s %s: %v", method, path, err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Fatalf("do request %s %s: %v", method, path, err)
	}
	defer func() { _ = resp.Body.Close() }()
	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		log.Fatalf("decode response %s %s: %v", method, path, err)
	}
	return result, resp.StatusCode
}

func healthCheck() error {
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get(baseURL + "/_info")
	if err != nil {
		return err
	}
	_ = resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("status %d", resp.StatusCode)
	}
	return nil
}

func mustLogin(role string) string {
	body, status := request("POST", "/dummyLogin", map[string]string{"role": role}, "")
	if status != 200 {
		log.Fatalf("dummyLogin failed for role %s: status %d", role, status)
	}
	token, ok := body["token"].(string)
	if !ok || token == "" {
		log.Fatalf("no token in dummyLogin response for role %s", role)
	}
	return token
}

func seedUsers() {
	users := []map[string]string{
		{"email": "alice@example.com", "password": "password123", "role": "user"},
		{"email": "bob@example.com", "password": "password123", "role": "user"},
		{"email": "carol@example.com", "password": "password123", "role": "user"},
	}
	for _, u := range users {
		request("POST", "/register", u, "")
	}
}

type roomSeed struct {
	name        string
	description string
	capacity    int
}

func seedRooms(adminToken string) []string {
	defs := []roomSeed{
		{"Переговорка Alpha", "Большой зал для совещаний", 12},
		{"Переговорка Beta", "Средняя переговорная комната", 6},
		{"Переговорка Gamma", "Маленькая переговорка", 3},
		{"Конференц-зал Delta", "VIP зал с проектором", 20},
	}
	var ids []string
	for _, d := range defs {
		body, status := request("POST", "/rooms/create", map[string]interface{}{
			"name":        d.name,
			"description": d.description,
			"capacity":    d.capacity,
		}, adminToken)
		if status != 201 {
			log.Printf("  warning: create room %q returned %d", d.name, status)
			continue
		}
		room, _ := body["room"].(map[string]interface{})
		id, _ := room["id"].(string)
		ids = append(ids, id)
	}
	return ids
}

type scheduleSeed struct {
	daysOfWeek []int
	startTime  string
	endTime    string
}

func seedSchedules(adminToken string, roomIDs []string) {
	schedules := []scheduleSeed{
		{[]int{1, 2, 3, 4, 5}, "09:00", "18:00"},
		{[]int{1, 2, 3, 4, 5}, "10:00", "17:00"},
		{[]int{1, 2, 3, 4, 5, 6, 7}, "08:00", "22:00"},
		{[]int{2, 4}, "13:00", "17:00"},
	}
	for i, roomID := range roomIDs {
		if i >= len(schedules) {
			break
		}
		s := schedules[i]
		_, status := request("POST", fmt.Sprintf("/rooms/%s/schedule/create", roomID), map[string]interface{}{
			"daysOfWeek": s.daysOfWeek,
			"startTime":  s.startTime,
			"endTime":    s.endTime,
		}, adminToken)
		if status != 201 {
			log.Printf("  warning: create schedule for room %s returned %d (already exists?)", roomID, status)
		}
	}
}

func seedBookings(userToken string, roomIDs []string) {
	targets := []struct {
		roomIdx    int
		isoWeekday int
	}{
		{0, 1},
		{1, 2},
		{2, 6},
	}

	for _, t := range targets {
		if t.roomIdx >= len(roomIDs) {
			continue
		}
		roomID := roomIDs[t.roomIdx]
		date := nextWeekday(t.isoWeekday)
		if date == "" {
			continue
		}

		slotsBody, status := request("GET", fmt.Sprintf("/rooms/%s/slots/list?date=%s", roomID, date), nil, userToken)
		if status != 200 {
			log.Printf("  warning: list slots for room %s on %s returned %d", roomID, date, status)
			continue
		}

		rawSlots, _ := slotsBody["slots"].([]interface{})
		if len(rawSlots) == 0 {
			log.Printf("  no slots for room %s on %s — skipping", roomID, date)
			continue
		}

		firstSlot, _ := rawSlots[0].(map[string]interface{})
		slotID, _ := firstSlot["id"].(string)

		bookBody, bookStatus := request("POST", "/bookings/create", map[string]interface{}{
			"slotId":               slotID,
			"createConferenceLink": true,
		}, userToken)
		if bookStatus != 201 {
			log.Printf("  warning: create booking returned %d", bookStatus)
			continue
		}

		booking, _ := bookBody["booking"].(map[string]interface{})
		bookingID, _ := booking["id"].(string)
		confLink, _ := booking["conferenceLink"].(string)
		if confLink == "" {
			confLink = "none"
		}
		log.Printf("  booked room %s on %s → booking=%s conf=%s", roomID, date, bookingID, confLink)
	}
}

func nextWeekday(iso int) string {
	now := time.Now().UTC()
	for i := 0; i < 7; i++ {
		d := now.AddDate(0, 0, i)
		if int(d.Weekday()) == isoToGoWeekday(iso) {
			return d.Format("2006-01-02")
		}
	}
	return ""
}

func isoToGoWeekday(iso int) int {
	if iso == 7 {
		return 0
	}
	return iso
}
