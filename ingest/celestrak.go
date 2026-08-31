package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"time"
)

// CelesTrak endpoints (docs/ARCHITECTURE.md §1).
const (
	ommURL    = "https://celestrak.org/NORAD/elements/gp.php?GROUP=active&FORMAT=json"
	satcatURL = "https://celestrak.org/pub/satcat.csv"
)

// fetchClient performs the (at most one per endpoint per run) HTTP GETs against
// CelesTrak with a descriptive User-Agent, bounded retries, and backoff.
type fetchClient struct {
	http       *http.Client
	userAgent  string
	maxRetries int
}

func newFetchClient() *fetchClient {
	return &fetchClient{
		http:       &http.Client{Timeout: 120 * time.Second},
		userAgent:  UserAgent,
		maxRetries: 4,
	}
}

// get fetches a URL with retries/backoff and returns the response body. It
// performs exactly one *successful* request per call (retries only on transient
// failures), honoring CelesTrak's "pull once per run" etiquette at the call
// sites in main.
func (c *fetchClient) get(ctx context.Context, url string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		if attempt > 0 {
			// Exponential backoff with jitter: 1s, 2s, 4s, 8s (+/- jitter).
			base := time.Duration(1<<(attempt-1)) * time.Second
			jitter := time.Duration(rand.Int63n(int64(500 * time.Millisecond)))
			wait := base + jitter
			logf("retry %d/%d for %s after %s (last error: %v)", attempt, c.maxRetries, url, wait.Round(time.Millisecond), lastErr)
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(wait):
			}
		}

		body, retryable, err := c.doOnce(ctx, url)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retryable {
			return nil, err
		}
	}
	return nil, fmt.Errorf("giving up after %d retries: %w", c.maxRetries, lastErr)
}

// doOnce issues a single request. The bool return is whether the failure is
// worth retrying (transient: network error, 5xx, or 429).
func (c *fetchClient) doOnce(ctx context.Context, url string) ([]byte, bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.userAgent)
	// Deliberately NOT setting Accept-Encoding: net/http only decompresses
	// transparently when the transport adds the header itself. Setting it by
	// hand yields the raw gzip stream (CelesTrak serves gp.php gzipped), which
	// decodeOMM then rejects as "not a JSON array".

	resp, err := c.http.Do(req)
	if err != nil {
		// Network/transport errors are transient.
		return nil, true, err
	}
	defer resp.Body.Close()

	// CelesTrak progressively blocks abusive clients; treat 429/5xx as transient,
	// 4xx (other than 429) as fatal (bad request / blocked / not found).
	switch {
	case resp.StatusCode == http.StatusOK:
		// fall through to read body
	case resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500:
		drain(resp.Body)
		return nil, true, fmt.Errorf("%s -> HTTP %d (transient)", url, resp.StatusCode)
	default:
		snippet := readSnippet(resp.Body)
		return nil, false, fmt.Errorf("%s -> HTTP %d (fatal): %s", url, resp.StatusCode, snippet)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 256<<20)) // 256 MiB ceiling
	if err != nil {
		return nil, true, fmt.Errorf("reading body from %s: %w", url, err)
	}
	if len(body) == 0 {
		return nil, true, errors.New("empty body")
	}
	return body, false, nil
}

// decodeOMM decodes raw OMM JSON bytes (from network or file) into records.
// CelesTrak occasionally returns an HTML error page or a literal "Invalid query"
// string with a 200; guard against a non-array payload.
func decodeOMM(body []byte) ([]OMM, error) {
	trimmed := trimLeadingSpace(body)
	if len(trimmed) == 0 || trimmed[0] != '[' {
		return nil, fmt.Errorf("OMM payload is not a JSON array (got %q...)", firstN(trimmed, 80))
	}
	var out []OMM
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("decode OMM JSON: %w", err)
	}
	if len(out) == 0 {
		return nil, errors.New("OMM payload decoded to zero records")
	}
	return out, nil
}

// fetchSATCAT pulls the SATCAT CSV (one request per run). Returns the raw bytes;
// parsing is in satcat.go.
func (c *fetchClient) fetchSATCAT(ctx context.Context) ([]byte, error) {
	body, err := c.get(ctx, satcatURL)
	if err != nil {
		return nil, fmt.Errorf("fetch SATCAT: %w", err)
	}
	return body, nil
}

func drain(r io.Reader) { _, _ = io.Copy(io.Discard, io.LimitReader(r, 1<<20)) }

func readSnippet(r io.Reader) string {
	b, _ := io.ReadAll(io.LimitReader(r, 256))
	return firstN(b, 200)
}

func trimLeadingSpace(b []byte) []byte {
	i := 0
	for i < len(b) {
		switch b[i] {
		case ' ', '\t', '\r', '\n', '\xef', '\xbb', '\xbf': // include UTF-8 BOM bytes
			i++
		default:
			return b[i:]
		}
	}
	return b[i:]
}

func firstN(b []byte, n int) string {
	if len(b) > n {
		return string(b[:n])
	}
	return string(b)
}
