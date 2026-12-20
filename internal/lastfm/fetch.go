package lastfm

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const (
	proxyBase   = "https://api.lastfmstats.com/2.0/"
	proxyOrigin = "https://lastfmstats.com"
	username    = "grumpylama"
	pageLimit   = 200
	maxRespSize = 4 << 20 // 4 MB
)

type recentTracksResponse struct {
	RecentTracks struct {
		Track []struct {
			Name string `json:"name"`
			Date struct {
				Uts string `json:"uts"`
			} `json:"date"`
		} `json:"track"`
		Attr struct {
			Page       string `json:"page"`
			PerPage    string `json:"perPage"`
			TotalPages string `json:"totalPages"`
			Total      string `json:"total"`
		} `json:"@attr"`
	} `json:"recenttracks"`
	Error   int    `json:"error"`
	Message string `json:"message"`
}

type Scrobble struct {
	Timestamp int64
	Date      string // "2006-01-02"
}

func FetchRecentTracks(ctx context.Context, client *http.Client, from int64, page int) ([]Scrobble, int, error) {
	u, err := url.Parse(proxyBase)
	if err != nil {
		return nil, 0, fmt.Errorf("parsing proxy URL: %w", err)
	}

	q := u.Query()
	q.Set("method", "user.getrecenttracks")
	q.Set("user", username)
	q.Set("limit", strconv.Itoa(pageLimit))
	q.Set("page", strconv.Itoa(page))
	q.Set("format", "json")
	if from > 0 {
		q.Set("from", strconv.FormatInt(from, 10))
	}
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, 0, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Origin", proxyOrigin)
	req.Header.Set("Referer", proxyOrigin+"/")

	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("making request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, 0, fmt.Errorf("unexpected status %d", resp.StatusCode)
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxRespSize+1))
	if err != nil {
		return nil, 0, fmt.Errorf("reading response: %w", err)
	}
	if int64(len(data)) > maxRespSize {
		return nil, 0, fmt.Errorf("response exceeds %d bytes", maxRespSize)
	}

	var result recentTracksResponse
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, 0, fmt.Errorf("parsing response: %w", err)
	}

	if result.Error != 0 {
		return nil, 0, fmt.Errorf("API error %d: %s", result.Error, result.Message)
	}

	totalPages, _ := strconv.Atoi(result.RecentTracks.Attr.TotalPages)

	var scrobbles []Scrobble
	for _, t := range result.RecentTracks.Track {
		if t.Date.Uts == "" {
			continue // now-playing track has no date
		}
		ts, err := strconv.ParseInt(t.Date.Uts, 10, 64)
		if err != nil {
			continue
		}
		scrobbles = append(scrobbles, Scrobble{
			Timestamp: ts,
			Date:      time.Unix(ts, 0).UTC().Format("2006-01-02"),
		})
	}

	return scrobbles, totalPages, nil
}
