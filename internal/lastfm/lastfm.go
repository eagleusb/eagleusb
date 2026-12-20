package lastfm

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"eagleusb/eagleusb/internal/util"
)

const (
	heatmapWeeks = 52
	initialDays  = 365
	requestDelay = 200 * time.Millisecond
)

func Run() error {
	log := util.Logger("lastfm")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	client := util.NewClient()

	cache, err := LoadCache()
	if err != nil {
		return fmt.Errorf("loading cache: %w", err)
	}

	log.Info("cache loaded", "days", len(cache.DailyCounts), "last_ts", cache.LastTimestamp)

	newScrobbles, err := fetchNewScrobbles(ctx, client, cache, log)
	if err != nil {
		return fmt.Errorf("fetching scrobbles: %w", err)
	}

	log.Info("fetch complete", "new_scrobbles", len(newScrobbles))

	for _, s := range newScrobbles {
		cache.DailyCounts[s.Date]++
		cache.Total++
		if s.Timestamp > cache.LastTimestamp {
			cache.LastTimestamp = s.Timestamp
		}
	}

	if err := SaveCache(cache); err != nil {
		return fmt.Errorf("saving cache: %w", err)
	}

	heatmap := RenderHeatmap(cache.DailyCounts, cache.Total, heatmapWeeks)

	state, err := util.LoadState()
	if err != nil {
		return fmt.Errorf("loading state: %w", err)
	}

	state.LastfmHeatmap = heatmap
	state.LastfmTotal = cache.Total

	if err := util.SaveState(state); err != nil {
		return fmt.Errorf("saving state: %w", err)
	}

	if err := util.WriteReadme(state); err != nil {
		return fmt.Errorf("writing readme: %w", err)
	}

	log.Info("readme updated", "total_scrobbles", cache.Total)
	return nil
}

func fetchNewScrobbles(ctx context.Context, client *http.Client, cache *ScrobbleCache, log *slog.Logger) ([]Scrobble, error) {
	var all []Scrobble

	from := cache.LastTimestamp
	if from == 0 {
		from = time.Now().UTC().AddDate(0, 0, -initialDays).Unix()
		log.Info("initial fetch", "from", time.Unix(from, 0).UTC().Format("2006-01-02"))
	} else {
		from++ // strictly after last cached scrobble
		log.Info("incremental fetch", "from", time.Unix(from, 0).UTC().Format("2006-01-02"))
	}

	page := 1
	for {
		scrobbles, totalPages, err := FetchRecentTracks(ctx, client, from, page)
		if err != nil {
			return nil, fmt.Errorf("fetching page %d: %w", page, err)
		}

		if len(scrobbles) == 0 {
			break
		}

		all = append(all, scrobbles...)
		log.Debug("page fetched", "page", page, "total_pages", totalPages, "count", len(scrobbles))

		if page >= totalPages {
			break
		}

		// Check if we've reached cached data (incremental fetch optimization)
		if cache.LastTimestamp > 0 {
			oldest := scrobbles[len(scrobbles)-1].Timestamp
			if oldest <= cache.LastTimestamp {
				// Filter out already-cached scrobbles
				var filtered []Scrobble
				for _, s := range scrobbles {
					if s.Timestamp > cache.LastTimestamp {
						filtered = append(filtered, s)
					}
				}
				all = all[:len(all)-len(scrobbles)]
				all = append(all, filtered...)
				break
			}
		}

		page++
		time.Sleep(requestDelay)
	}

	return all, nil
}
