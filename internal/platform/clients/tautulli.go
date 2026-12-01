package clients

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// maxErrorBodyBytes caps how much of a non-2xx upstream body is read into an
// error message, which can end up in logs and HTTP responses.
const maxErrorBodyBytes = 4 << 10

type TautulliClient struct {
	BaseURL string
	APIKey  string
	HTTP    *http.Client
}

func NewTautulliClient(url, apiKey string) *TautulliClient {
	return &TautulliClient{
		BaseURL: url,
		APIKey:  apiKey,
		HTTP: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// --- Typed response structs for the Tautulli API ---

// TautulliResponse is the top-level envelope for every Tautulli API reply.
type TautulliResponse struct {
	Response struct {
		Data    json.RawMessage `json:"data"`
		Result  string          `json:"result"`
		Message string          `json:"message"`
	} `json:"response"`
}

// RecentlyAddedItem represents a single item from get_recently_added.
type RecentlyAddedItem struct {
	RatingKey        int     `json:"rating_key"`
	Title            string  `json:"title"`
	Type             string  `json:"type"`
	Thumb            string  `json:"thumb"`
	Year             int     `json:"year"`
	ParentTitle      string  `json:"parent_title"`      // for episodes
	GrandparentTitle string  `json:"grandparent_title"` // for episodes
	MediaType        string  `json:"media_type"`
	Genres           string  `json:"genres"`
	Rating           float64 `json:"rating"`
}

// recentlyAddedData is the inner data structure for get_recently_added.
type recentlyAddedData struct {
	RecentlyAdded []RecentlyAddedItem `json:"recently_added"`
}

// HomeStatsItem represents a single row from get_home_stats (top_movies, top_tv).
type HomeStatsItem struct {
	Title     string `json:"title"`
	Total     int    `json:"total"`
	RatingKey int    `json:"rating_key"`
	SectionID int    `json:"section_id"`
	// MediaType is derived from the stat the row came from: "movie" for
	// top_movies, "show" for top_tv.
	MediaType string `json:"media_type"`
}

// mediaTypeForStat maps a get_home_stats stat_id to the media type its rows
// describe. It returns "" for stats that are not per-title.
func mediaTypeForStat(statID string) string {
	switch statID {
	case "top_movies":
		return "movie"
	case "top_tv":
		return "show"
	default:
		return ""
	}
}

// homeStatsData is the inner data structure for get_home_stats.
type homeStatsData struct {
	StatID string          `json:"stat_id"`
	Rows   json.RawMessage `json:"rows"`
}

// homeStatsRow is a generic row used for both top watched and genre rows.
type homeStatsRow struct {
	Title     string `json:"title"`
	Total     int    `json:"total"`
	RatingKey int    `json:"rating_key"`
	SectionID int    `json:"section_id"`
	Genre     string `json:"genre"`
}

// watchHistoryData is the inner data structure for get_history.
type watchHistoryData struct {
	RecordsFiltered int `json:"recordsFiltered"`
}

// HomeStatsResult contains both top watched items and top genres from a
// single get_home_stats API call, avoiding duplicate HTTP requests.
type HomeStatsResult struct {
	TopWatched []HomeStatsItem
	TopGenres  []string
}

// WatchInfo holds the watch count for a media item.
type WatchInfo struct {
	WatchCount int
}

// --- Helper for decoding Tautulli responses ---

// redactErr strips the API key from an error message. Transport errors from
// net/http embed the full request URL, which carries the key as a query
// parameter, so any error that leaves this client must pass through here.
func (c *TautulliClient) redactErr(err error) error {
	if err == nil || c.APIKey == "" {
		return err
	}
	msg := c.redact(err.Error())
	if msg == err.Error() {
		return err
	}
	return errors.New(msg)
}

// redact replaces the API key, raw or query-encoded as it appears in URLs.
func (c *TautulliClient) redact(s string) string {
	if c.APIKey == "" {
		return s
	}
	s = strings.ReplaceAll(s, c.APIKey, "[REDACTED]")
	return strings.ReplaceAll(s, url.QueryEscape(c.APIKey), "[REDACTED]")
}

// redactTruncated redacts a body cut at a read limit: it also drops a trailing
// partial key (raw or encoded) that the cut left behind.
func (c *TautulliClient) redactTruncated(s string) string {
	s = c.redact(s)
	if c.APIKey == "" {
		return s
	}
	for _, k := range []string{c.APIKey, url.QueryEscape(c.APIKey)} {
		for n := min(len(k)-1, len(s)); n > 0; n-- {
			if strings.HasSuffix(s, k[:n]) {
				s = s[:len(s)-n]
				break
			}
		}
	}
	return s
}

func (c *TautulliClient) doRequest(params url.Values) (*TautulliResponse, error) {
	params.Set("apikey", c.APIKey)
	fullURL := c.BaseURL + "/api/v2?" + params.Encode()
	resp, err := c.HTTP.Get(fullURL)
	if err != nil {
		return nil, c.redactErr(err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBodyBytes+1))
		body := c.redact(string(bodyBytes))
		if len(bodyBytes) > maxErrorBodyBytes {
			body = c.redactTruncated(string(bodyBytes[:maxErrorBodyBytes]))
		}
		return nil, fmt.Errorf("tautulli API returned status %d: %s", resp.StatusCode, body)
	}

	var tautulliResp TautulliResponse
	if err := json.NewDecoder(resp.Body).Decode(&tautulliResp); err != nil {
		return nil, err
	}

	if len(tautulliResp.Response.Data) == 0 || string(tautulliResp.Response.Data) == "null" {
		return nil, fmt.Errorf("missing data field in Tautulli API response")
	}

	return &tautulliResp, nil
}

// unmarshalHomeStats decodes the raw data field into individual homeStatsData
// entries, gracefully skipping any array elements that are not JSON objects
// (e.g. stray strings or numbers that the Tautulli API may include).
func unmarshalHomeStats(raw json.RawMessage) ([]homeStatsData, error) {
	// First try direct unmarshal into []homeStatsData (fast path for clean data).
	var stats []homeStatsData
	if err := json.Unmarshal(raw, &stats); err == nil {
		return stats, nil
	}

	// Slow path: decode as []json.RawMessage and try each element individually.
	// Reset stats since the fast path may have partially populated it before failing.
	stats = nil

	var rawItems []json.RawMessage
	if err := json.Unmarshal(raw, &rawItems); err != nil {
		return nil, fmt.Errorf("failed to unmarshal home_stats data: %w", err)
	}

	for _, item := range rawItems {
		var stat homeStatsData
		if err := json.Unmarshal(item, &stat); err != nil {
			continue // skip non-object entries
		}
		stats = append(stats, stat)
	}
	return stats, nil
}

// unmarshalHomeStatsRows decodes the Rows field of a homeStatsData entry.
// Null or empty rows are acceptable (returns empty slice, no error).
// Malformed rows (wrong type or bad elements) return an error.
func unmarshalHomeStatsRows(raw json.RawMessage) ([]homeStatsRow, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil // null/missing rows are acceptable
	}
	var rows []homeStatsRow
	if err := json.Unmarshal(raw, &rows); err != nil {
		return nil, fmt.Errorf("failed to unmarshal home_stats rows: %w", err)
	}
	return rows, nil
}

// --- Public API methods ---

// maxWatchHistoryBatch caps how many watch-history lookups one batch may
// trigger, and maxWatchHistoryWorkers how many run concurrently, so an
// oversized upstream response cannot fan out into unbounded requests.
const (
	maxWatchHistoryBatch   = 100
	maxWatchHistoryWorkers = 8
)

func (c *TautulliClient) GetWatchHistoryBatch(ratingKeys []string) (map[string]WatchInfo, error) {
	results := make(map[string]WatchInfo)
	if len(ratingKeys) == 0 {
		return results, nil
	}

	type batchResult struct {
		key   string
		count int
		err   error
	}

	// Each key costs one HTTP request, so duplicates are dropped and the
	// batch is capped before any work starts.
	seen := make(map[string]bool, len(ratingKeys))
	unique := make([]string, 0, len(ratingKeys))
	for _, k := range ratingKeys {
		if k == "" || seen[k] {
			continue
		}
		seen[k] = true
		unique = append(unique, k)
		if len(unique) == maxWatchHistoryBatch {
			break
		}
	}
	ratingKeys = unique

	// A fixed pool of workers bounds concurrent requests to Tautulli
	// regardless of how many keys the batch holds.
	jobs := make(chan string)
	ch := make(chan batchResult, len(ratingKeys))
	var wg sync.WaitGroup
	for w := 0; w < min(maxWatchHistoryWorkers, len(ratingKeys)); w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for k := range jobs {
				count, err := c.GetWatchHistory(k)
				ch <- batchResult{key: k, count: count, err: err}
			}
		}()
	}
	for _, key := range ratingKeys {
		jobs <- key
	}
	close(jobs)
	wg.Wait()
	close(ch)

	var errCount int
	for res := range ch {
		if res.err == nil {
			results[res.key] = WatchInfo{WatchCount: res.count}
		} else {
			errCount++
			log.Printf("Warning: failed to get watch history for rating key %v: %v", res.key, c.redactErr(res.err))
		}
	}

	if errCount > 0 && errCount > len(ratingKeys)/2 {
		return results, fmt.Errorf("%d out of %d watch history queries failed", errCount, len(ratingKeys))
	}

	return results, nil
}

func (c *TautulliClient) GetRecentlyAdded(count int) ([]RecentlyAddedItem, error) {
	params := url.Values{}
	params.Set("cmd", "get_recently_added")
	params.Set("count", fmt.Sprintf("%d", count))

	tautulliResp, err := c.doRequest(params)
	if err != nil {
		return nil, err
	}

	var data recentlyAddedData
	if err := json.Unmarshal(tautulliResp.Response.Data, &data); err != nil {
		return nil, fmt.Errorf("failed to unmarshal recently_added data: %w", err)
	}

	if data.RecentlyAdded == nil {
		return nil, fmt.Errorf("missing recently_added field in Tautulli API response")
	}

	// Enforce the requested count locally: the response length is upstream
	// data and drives follow-up requests per item.
	if count >= 0 && len(data.RecentlyAdded) > count {
		data.RecentlyAdded = data.RecentlyAdded[:count]
	}

	return data.RecentlyAdded, nil
}

func (c *TautulliClient) GetWatchHistory(ratingKey string) (int, error) {
	params := url.Values{}
	params.Set("cmd", "get_history")
	params.Set("rating_key", ratingKey)

	tautulliResp, err := c.doRequest(params)
	if err != nil {
		return 0, err
	}

	// The data field must be a JSON object for watch history.
	if len(tautulliResp.Response.Data) == 0 || tautulliResp.Response.Data[0] != '{' {
		return 0, fmt.Errorf("data field is not a map in watch history response")
	}

	var data watchHistoryData
	if err := json.Unmarshal(tautulliResp.Response.Data, &data); err != nil {
		return 0, fmt.Errorf("failed to unmarshal watch history data: %w", err)
	}

	return data.RecordsFiltered, nil
}

func (c *TautulliClient) GetTopWatched(count int) ([]HomeStatsItem, error) {
	params := url.Values{}
	params.Set("cmd", "get_home_stats")
	params.Set("count", fmt.Sprintf("%d", count))

	tautulliResp, err := c.doRequest(params)
	if err != nil {
		return nil, err
	}

	stats, err := unmarshalHomeStats(tautulliResp.Response.Data)
	if err != nil {
		return nil, err
	}

	var items []HomeStatsItem
	for _, stat := range stats {
		if stat.StatID == "top_movies" || stat.StatID == "top_tv" {
			rows, err := unmarshalHomeStatsRows(stat.Rows)
			if err != nil {
				return nil, err
			}
			for _, row := range rows {
				items = append(items, HomeStatsItem{
					Title:     row.Title,
					Total:     row.Total,
					RatingKey: row.RatingKey,
					SectionID: row.SectionID,
					MediaType: mediaTypeForStat(stat.StatID),
				})
			}
		}
	}

	return items, nil
}

func (c *TautulliClient) GetTopGenres(count int) ([]string, error) {
	params := url.Values{}
	params.Set("cmd", "get_home_stats")
	params.Set("count", fmt.Sprintf("%d", count))

	tautulliResp, err := c.doRequest(params)
	if err != nil {
		return nil, err
	}

	stats, err := unmarshalHomeStats(tautulliResp.Response.Data)
	if err != nil {
		return nil, err
	}

	var genres []string
	for _, stat := range stats {
		if stat.StatID == "top_genres" {
			rows, err := unmarshalHomeStatsRows(stat.Rows)
			if err != nil {
				return nil, err
			}
			for _, row := range rows {
				if row.Genre != "" {
					genres = append(genres, row.Genre)
				}
			}
		}
	}

	return genres, nil
}

// GetHomeStatsAll makes a single API call to get_home_stats and extracts
// both top watched items and top genres from the response.
func (c *TautulliClient) GetHomeStatsAll(count int) (*HomeStatsResult, error) {
	params := url.Values{}
	params.Set("cmd", "get_home_stats")
	params.Set("count", fmt.Sprintf("%d", count))

	tautulliResp, err := c.doRequest(params)
	if err != nil {
		return nil, err
	}

	stats, err := unmarshalHomeStats(tautulliResp.Response.Data)
	if err != nil {
		return nil, err
	}

	homeStats := &HomeStatsResult{}

	for _, stat := range stats {
		// Extract top watched (top_movies, top_tv)
		if stat.StatID == "top_movies" || stat.StatID == "top_tv" {
			rows, err := unmarshalHomeStatsRows(stat.Rows)
			if err != nil {
				return nil, err
			}
			for _, row := range rows {
				homeStats.TopWatched = append(homeStats.TopWatched, HomeStatsItem{
					Title:     row.Title,
					Total:     row.Total,
					RatingKey: row.RatingKey,
					SectionID: row.SectionID,
					MediaType: mediaTypeForStat(stat.StatID),
				})
			}
		}

		// Extract top genres
		if stat.StatID == "top_genres" {
			rows, err := unmarshalHomeStatsRows(stat.Rows)
			if err != nil {
				return nil, err
			}
			for _, row := range rows {
				if row.Genre != "" {
					homeStats.TopGenres = append(homeStats.TopGenres, row.Genre)
				}
			}
		}
	}

	return homeStats, nil
}
