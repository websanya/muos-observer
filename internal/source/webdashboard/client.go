package webdashboard

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/websanya/muos-observer/internal/config"
	"github.com/websanya/muos-observer/internal/model"
	"github.com/websanya/muos-observer/internal/muos"
)

// FetchError wraps an HTTP/decode failure with a bounded normalized ErrorClass.
type FetchError struct {
	Class model.ErrorClass
	Err   error
}

func (e *FetchError) Error() string {
	if e.Err == nil {
		return string(e.Class)
	}
	return fmt.Sprintf("%s: %v", e.Class, e.Err)
}

func (e *FetchError) Unwrap() error { return e.Err }

type IdentityMismatch struct {
	Site           string
	URL            string
	ObservedSerial string
	ObservedMAC    string
	ObservedHost   string
}

type ProbeResult struct {
	Found      bool
	Site       string
	Endpoint   config.EndpointConfig
	Status     *muos.StatusPayload
	Detail     *muos.DetailPayload
	ErrorClass model.ErrorClass
	Mismatches []IdentityMismatch
}

type Client struct {
	timeout      time.Duration
	maxBodyBytes int64
}

func NewClient(timeout time.Duration, maxBodyBytes int64) *Client {
	if timeout <= 0 {
		timeout = 1500 * time.Millisecond
	}
	if maxBodyBytes <= 0 {
		maxBodyBytes = 2 << 20
	}
	return &Client{
		timeout:      timeout,
		maxBodyBytes: maxBodyBytes,
	}
}

func (c *Client) httpClient(ep config.EndpointConfig) *http.Client {
	tr := &http.Transport{
		DisableKeepAlives: true,
		DialContext: (&net.Dialer{
			Timeout: c.timeout,
		}).DialContext,
		TLSHandshakeTimeout:   c.timeout,
		ResponseHeaderTimeout: c.timeout,
	}
	if ep.TLSInsecureSkipVerify {
		tr.TLSClientConfig = &tls.Config{
			MinVersion:         tls.VersionTLS12,
			InsecureSkipVerify: true, // #nosec G402 -- explicit per-endpoint tls_insecure_skip_verify opt-in for self-signed LAN proxies
		}
	}
	return &http.Client{
		Transport: tr,
		Timeout:   c.timeout,
	}
}

func (c *Client) getBytes(ctx context.Context, ep config.EndpointConfig, path string) ([]byte, *FetchError) {
	reqCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	target := strings.TrimRight(ep.URL, "/") + path
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, target, nil)
	if err != nil {
		return nil, &FetchError{Class: model.ErrorHTTPStatus, Err: err}
	}
	req.Header.Set("User-Agent", "muos-observer/1.0")
	for k, v := range ep.Headers {
		req.Header.Set(k, v)
	}

	resp, err := c.httpClient(ep).Do(req)
	if err != nil {
		return nil, &FetchError{Class: classifyNetError(err), Err: err}
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return nil, &FetchError{
			Class: model.ErrorHTTPStatus,
			Err:   fmt.Errorf("unexpected HTTP %d", resp.StatusCode),
		}
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, c.maxBodyBytes+1))
	if err != nil {
		return nil, &FetchError{Class: classifyNetError(err), Err: err}
	}
	if int64(len(data)) > c.maxBodyBytes {
		return nil, &FetchError{
			Class: model.ErrorBodyTooLarge,
			Err:   fmt.Errorf("response exceeded %d bytes", c.maxBodyBytes),
		}
	}
	return data, nil
}

// FetchRaw retrieves the raw JSON response bytes from a handheld endpoint path (used by probe -dump-sanitized).
func (c *Client) FetchRaw(ctx context.Context, ep config.EndpointConfig, path string) ([]byte, *FetchError) {
	return c.getBytes(ctx, ep, path)
}

func (c *Client) FetchStatus(ctx context.Context, ep config.EndpointConfig) (*muos.StatusPayload, *FetchError) {
	raw, ferr := c.getBytes(ctx, ep, "/state/status.json")
	if ferr != nil {
		return nil, ferr
	}
	status, err := muos.ParseStatus(raw)
	if err != nil {
		return nil, &FetchError{Class: model.ErrorDecode, Err: err}
	}
	return status, nil
}

func (c *Client) FetchDetail(ctx context.Context, ep config.EndpointConfig) (*muos.DetailPayload, *FetchError) {
	raw, ferr := c.getBytes(ctx, ep, "/state/detail.json")
	if ferr != nil {
		return nil, ferr
	}
	detail, err := muos.ParseDetail(raw)
	if err != nil {
		return nil, &FetchError{Class: model.ErrorDecode, Err: err}
	}
	return detail, nil
}

func (c *Client) FetchTracker(ctx context.Context, ep config.EndpointConfig) ([]muos.TrackerEntry, *FetchError) {
	raw, ferr := c.getBytes(ctx, ep, "/state/tracker.json")
	if ferr != nil {
		return nil, ferr
	}
	entries, err := muos.ParseTracker(raw)
	if err != nil {
		return nil, &FetchError{Class: model.ErrorDecode, Err: err}
	}
	return entries, nil
}

// Probe implements fast-path + same-cycle concurrent roaming with identity verification
// and deterministic endpoint priority.
func (c *Client) Probe(
	ctx context.Context,
	endpoints []config.EndpointConfig,
	lastSite string,
	identity config.IdentityConfig,
	confirmLastSiteIdentity bool,
) ProbeResult {
	var mismatches []IdentityMismatch
	var lastErr model.ErrorClass

	// 1. Fast path: try last active site first.
	lastIdx := -1
	if lastSite != "" {
		for i, ep := range endpoints {
			if ep.Site == lastSite {
				lastIdx = i
				break
			}
		}
	}

	if lastIdx >= 0 {
		ep := endpoints[lastIdx]
		needDetail := confirmLastSiteIdentity && identity.HasConstraint()
		res, mm, errClass := c.probeOne(ctx, ep, identity, needDetail)
		if res != nil {
			res.Mismatches = mismatches
			return *res
		}
		if mm != nil {
			mismatches = append(mismatches, *mm)
		}
		lastErr = errClass
	}

	// 2. Same-cycle concurrent fallback across remaining endpoints.
	type candidate struct {
		priority int
		res      *ProbeResult
		mm       *IdentityMismatch
		errClass model.ErrorClass
	}

	var remaining []int
	for i := range endpoints {
		if i == lastIdx {
			continue
		}
		remaining = append(remaining, i)
	}
	if len(remaining) == 0 {
		if lastErr == model.ErrorNone {
			lastErr = model.ErrorOfflineTimeout
		}
		return ProbeResult{Found: false, ErrorClass: lastErr, Mismatches: mismatches}
	}

	results := make([]candidate, len(remaining))
	var wg sync.WaitGroup
	// Wait for all probe goroutines to drain cleanly within bounded per-request timeouts;
	// never cancel early on failures or foreign responses.
	for idx, epIdx := range remaining {
		wg.Add(1)
		go func(slot int, priority int, ep config.EndpointConfig) {
			defer wg.Done()
			needDetail := identity.HasConstraint()
			res, mm, errClass := c.probeOne(ctx, ep, identity, needDetail)
			results[slot] = candidate{
				priority: priority,
				res:      res,
				mm:       mm,
				errClass: errClass,
			}
		}(idx, epIdx, endpoints[epIdx])
	}
	wg.Wait()

	var winner *candidate
	for i := range results {
		r := &results[i]
		if r.mm != nil {
			mismatches = append(mismatches, *r.mm)
		}
		if r.res != nil {
			if winner == nil || r.priority < winner.priority {
				winner = r
			}
		} else if r.errClass != model.ErrorNone && lastErr == model.ErrorNone {
			lastErr = r.errClass
		}
	}

	if winner != nil {
		out := *winner.res
		out.Mismatches = mismatches
		return out
	}

	if len(mismatches) > 0 {
		lastErr = model.ErrorIdentityMismatch
	}
	if lastErr == model.ErrorNone {
		lastErr = model.ErrorOfflineTimeout
	}
	return ProbeResult{
		Found:      false,
		ErrorClass: lastErr,
		Mismatches: mismatches,
	}
}

func (c *Client) probeOne(
	ctx context.Context,
	ep config.EndpointConfig,
	identity config.IdentityConfig,
	needDetail bool,
) (*ProbeResult, *IdentityMismatch, model.ErrorClass) {
	status, ferr := c.FetchStatus(ctx, ep)
	if ferr != nil {
		return nil, nil, ferr.Class
	}
	var detail *muos.DetailPayload
	if needDetail {
		var derr *FetchError
		detail, derr = c.FetchDetail(ctx, ep)
		if derr != nil {
			return nil, nil, derr.Class
		}
		if !detail.MatchesIdentity(identity) {
			mm := &IdentityMismatch{
				Site: ep.Site,
				URL:  ep.URL,
			}
			if detail.System != nil {
				mm.ObservedSerial = detail.System.Serial
			}
			if detail.Network != nil {
				mm.ObservedMAC = detail.Network.MAC
				mm.ObservedHost = detail.Network.Hostname
			}
			return nil, mm, model.ErrorIdentityMismatch
		}
	}
	return &ProbeResult{
		Found:    true,
		Site:     ep.Site,
		Endpoint: ep,
		Status:   status,
		Detail:   detail,
	}, nil, model.ErrorNone
}

func classifyNetError(err error) model.ErrorClass {
	if errors.Is(err, context.DeadlineExceeded) {
		return model.ErrorOfflineTimeout
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return model.ErrorOfflineTimeout
	}
	if errors.Is(err, syscall.ECONNREFUSED) {
		return model.ErrorConnectionRefused
	}
	if strings.Contains(strings.ToLower(err.Error()), "connection refused") {
		return model.ErrorConnectionRefused
	}
	return model.ErrorOfflineTimeout
}
