package util

import (
	"log/slog"
	"net/http"
	"net/url"
	"time"
)

type loggingTransport struct {
	inner http.RoundTripper
	log   *slog.Logger
}

func redactURL(u *url.URL) string {
	redacted := *u
	redacted.RawQuery = ""
	redacted.Fragment = ""
	return redacted.String()
}

func (t *loggingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	logURL := redactURL(req.URL)

	t.log.Debug("http request",
		"method", req.Method,
		"url", logURL,
	)

	start := time.Now()
	resp, err := t.inner.RoundTrip(req)
	duration := time.Since(start)

	if err != nil {
		t.log.Error("http error",
			"method", req.Method,
			"url", logURL,
			"duration", duration,
			"err", err,
		)
		return nil, err
	}

	t.log.Debug("http response",
		"method", req.Method,
		"url", logURL,
		"status", resp.StatusCode,
		"duration", duration,
	)

	return resp, nil
}
