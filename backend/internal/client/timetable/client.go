package timetable

import (
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/OMikkel/au-timetable-app/backend/pkg/gwtrpc/encoder"
	"github.com/OMikkel/au-timetable-app/backend/pkg/logger"
)

var (
	CSRF_TOKEN_REGEX = regexp.MustCompile(`var csrfToken = "([a-f0-9\-]+)";`)
	REFRESH_INTERVAL = 30 * time.Minute
	SITE             = "https://timetable.au.dk/schedule"
	MODULE_BASE      = "https://timetable.au.dk/mytimetable/"
	PERMUTATION      = "F943320AB66B64CED93C40CE6A5B4B47"
)

// Client handles communication with the AU timetable API
type Client struct {
	Encoder     *encoder.Encoder
	SessionID   string
	Permutation string
	ModuleBase  string
	CSRFToken   string
}

func New() (*Client, error) {
	c := &Client{}
	err := c.refreshTokens()
	if err != nil {
		return nil, fmt.Errorf("failed to setup timetable client: %v", err)
	}
	c.ModuleBase = MODULE_BASE
	c.Permutation = PERMUTATION
	c.Encoder = encoder.NewEncoder(c.ModuleBase, c.Permutation)

	go c.startTokenRefresh()

	return c, nil
}

func (c *Client) startTokenRefresh() {
	ticker := time.NewTicker(REFRESH_INTERVAL)
	defer ticker.Stop()

	for range ticker.C {
		err := c.refreshTokens()
		if err != nil {
			logger.Error("Failed to refresh tokens", map[string]interface{}{
				"error": err.Error(),
			})
			return
		}
		logger.Info("Refreshed session tokens", map[string]interface{}{
			"session_id": c.SessionID,
		})
	}
}

// refreshTokens gets a new session ID and CSRF token
func (c *Client) refreshTokens() error {
	resp, err := http.Get(SITE)
	if err != nil {
		return fmt.Errorf("failed to get initial page: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	// Extract session ID from cookie
	for _, cookie := range resp.Cookies() {
		if cookie.Name == "JSESSIONID" {
			c.SessionID = cookie.Value
		}
	}
	if c.SessionID == "" {
		return fmt.Errorf("missing JSESSIONID cookie")
	}

	// Extract CSRF token from response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	matches := CSRF_TOKEN_REGEX.FindStringSubmatch(string(body))
	if len(matches) < 2 {
		return fmt.Errorf("csrf token not found in the response body")
	}

	c.CSRFToken = matches[1]
	if c.CSRFToken == "" {
		return fmt.Errorf("missing X-CSRF-Token header")
	}

	logger.Info("Initialized session tokens", map[string]interface{}{
		"session_id": c.SessionID,
	})
	return nil
}

// request sends a GWT-RPC request to the timetable service
func (c *Client) request(payload string) (*http.Response, error) {
	reader := strings.NewReader(payload)

	req, err := http.NewRequest("POST", c.ModuleBase+"scheduleService", reader)
	if err != nil {
		logger.Error("Failed to create timetable request", map[string]interface{}{
			"error": err.Error(),
		})
		return nil, fmt.Errorf("failed to create request: %v", err)
	}

	req.Header.Set("Content-Type", "text/x-gwt-rpc; charset=utf-8")
	req.Header.Set("X-CSRF-Token", c.CSRFToken)
	req.Header.Set("Cookie", "JSESSIONID="+c.SessionID)
	req.Header.Set("X-GWT-Permutation", c.Permutation)
	req.Header.Set("X-GWT-Module-Base", c.ModuleBase)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/141.0.0.0 Safari/537.36")
	req.Header.Set("Referer", SITE)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		logger.Error("Failed to execute timetable request", map[string]interface{}{
			"error": err.Error(),
		})
		return nil, fmt.Errorf("failed to make request: %v", err)
	}

	return resp, nil
}

// GetTimeTables searches for available rooms/resources
func (c *Client) GetTimeTables(search string) (*http.Response, error) {
	return c.request(c.Encoder.EncodeGetTimeTablesCall(search))
}

// GetSchedule fetches the schedule for a given date range
func (c *Client) GetSchedule(dateRange encoder.ScheduleDateRange) (*http.Response, error) {
	return c.request(c.Encoder.EncodeGetScheduleCall(dateRange))
}

// SubscribeRoom subscribes to room updates
func (c *Client) SubscribeRoom(room string) (*http.Response, error) {
	return c.request(c.Encoder.EncodeSubscribeRoomCall(room))
}

// UnsubscribeRoom unsubscribes from room updates
func (c *Client) UnsubscribeRoom(room string) (*http.Response, error) {
	return c.request(c.Encoder.EncodeUnsubscribeRoomCall(room))
}
