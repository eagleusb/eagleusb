package lastfm

import (
	"encoding/json"
	"fmt"
	"os"
)

const cacheFile = "data/scrobble-cache.json"

type ScrobbleCache struct {
	LastTimestamp int64          `json:"last_timestamp"`
	DailyCounts   map[string]int `json:"daily_counts"`
	Total         int            `json:"total"`
}

func LoadCache() (*ScrobbleCache, error) {
	data, err := os.ReadFile(cacheFile)
	if err != nil {
		if os.IsNotExist(err) {
			return &ScrobbleCache{DailyCounts: make(map[string]int)}, nil
		}
		return nil, fmt.Errorf("reading cache: %w", err)
	}

	var c ScrobbleCache
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("parsing cache: %w", err)
	}
	if c.DailyCounts == nil {
		c.DailyCounts = make(map[string]int)
	}
	return &c, nil
}

func SaveCache(c *ScrobbleCache) error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling cache: %w", err)
	}
	if err := os.WriteFile(cacheFile, data, 0644); err != nil {
		return fmt.Errorf("writing cache: %w", err)
	}
	return nil
}
