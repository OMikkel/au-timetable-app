package api

import (
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"test/encoder"
	"test/logger"
	"time"
)

type Requester struct {
	Encoder     *encoder.Encoder
	SessionID   string
	Permutation string
	ModuleBase  string
	CSRFToken   string
}

func NewRequester() (*Requester, error) {
	r := &Requester{}
	err := r.getTokens()
	if err != nil {
		return nil, fmt.Errorf("failed to setup requester: %v", err)
	}
	r.ModuleBase = "https://timetable.au.dk/mytimetable/"
	r.Permutation = "F943320AB66B64CED93C40CE6A5B4B47"
	r.Encoder = encoder.NewEncoder(r.ModuleBase, r.Permutation)

	go func() {
		// Refresh tokens every 30 minutes
		for range time.Tick(30 * time.Minute) {
			err := r.getTokens()
			if err != nil {
				logger.Error("Failed to refresh tokens", map[string]interface{}{
					"error": err.Error(),
				})
				return
			}
			logger.Info("Refreshed session tokens", map[string]interface{}{
				"session_id": r.SessionID,
			})
		}
	}()

	return r, nil
}

func (r *Requester) getTokens() error {
	resp, err := http.Get("https://timetable.au.dk/schedule")
	if err != nil {
		return fmt.Errorf("failed to get initial page: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}
	for _, cookie := range resp.Cookies() {
		if cookie.Name == "JSESSIONID" {
			r.SessionID = cookie.Value
		}
	}
	if r.SessionID == "" {
		return fmt.Errorf("missing JSESSIONID cookie")
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	re := regexp.MustCompile(`var csrfToken = "([a-f0-9\-]+)";`)
	matches := re.FindStringSubmatch(string(body))
	if len(matches) < 2 {
		return fmt.Errorf("csrf token not found in the response body")
	}

	r.CSRFToken = matches[1]
	if r.CSRFToken == "" {
		return fmt.Errorf("missing X-CSRF-Token header")
	}
	logger.Info("Initialized session tokens", map[string]interface{}{
		"session_id": r.SessionID,
	})
	return nil
}

func (r *Requester) requestScheduleService(payload string) (*http.Response, error) {
	reader := strings.NewReader(payload)

	req, err := http.NewRequest("POST", r.ModuleBase+"scheduleService", reader)
	if err != nil {
		logger.Error("Failed to create timetable request", map[string]interface{}{
			"error": err.Error(),
		})
		return nil, fmt.Errorf("failed to create request: %v", err)
	}
	req.Header.Set("Content-Type", "text/x-gwt-rpc; charset=utf-8")
	req.Header.Set("X-CSRF-Token", r.CSRFToken)
	req.Header.Set("Cookie", "JSESSIONID="+r.SessionID)
	req.Header.Set("X-GWT-Permutation", r.Permutation)
	req.Header.Set("X-GWT-Module-Base", r.ModuleBase)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/141.0.0.0 Safari/537.36")
	req.Header.Set("Referer", "https://timetable.au.dk/schedule")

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

func (r *Requester) RequestGetTimeTables(search string) (*http.Response, error) {
	return r.requestScheduleService(r.Encoder.EncodeGetTimeTablesCall(search))
}

func (r *Requester) RequestGetSchedule(dateRange encoder.ScheduleDateRange) (*http.Response, error) {
	return r.requestScheduleService(r.Encoder.EncodeGetScheduleCall(dateRange))
}

func (r *Requester) RequestSubscribeRoom(room string) (*http.Response, error) {
	return r.requestScheduleService(r.Encoder.EncodeSubscribeRoomCall(room))
}

func (r *Requester) RequestUnsubscribeRoom(room string) (*http.Response, error) {
	return r.requestScheduleService(r.Encoder.EncodeUnsubscribeRoomCall(room))
}
