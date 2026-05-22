package fetch

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"sync"
	"time"
)

type Cli struct {
	hc *http.Client
	r  *rand.Rand
	mu sync.Mutex
}

func New() *Cli {
	tr := &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		MaxIdleConns:          1000,
		MaxIdleConnsPerHost:   200,
		MaxConnsPerHost:       300,
		IdleConnTimeout:       120 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 15 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}
	return &Cli{
		hc: &http.Client{Transport: tr, Timeout: 35 * time.Second},
		r:  rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

var uas = []string{
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/137.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.5 Safari/605.1.15",
	"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/137.0.0.0 Safari/537.36",
}

func (c *Cli) Get(ctx context.Context, u string) ([]byte, int, error) {
	var last error
	for i := 0; i < 4; i++ {
		b, s, err := c.once(ctx, u)
		if err == nil {
			return b, s, nil
		}
		last = err
		if !retryable(err, s) {
			return nil, s, err
		}
		select {
		case <-ctx.Done():
			return nil, 0, ctx.Err()
		case <-time.After(time.Duration(i+1) * 250 * time.Millisecond):
		}
	}
	if last == nil {
		last = errors.New("fetch failed")
	}
	return nil, 0, last
}

func (c *Cli) once(ctx context.Context, u string) ([]byte, int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	req.Header.Set("Cache-Control", "no-cache")
	req.Header.Set("Pragma", "no-cache")
	req.Header.Set("Sec-Fetch-Dest", "document")
	req.Header.Set("Sec-Fetch-Mode", "navigate")
	req.Header.Set("Sec-Fetch-Site", "none")
	req.Header.Set("Upgrade-Insecure-Requests", "1")
	req.Header.Set("User-Agent", c.ua())

	res, err := c.hc.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer res.Body.Close()

	b, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, res.StatusCode, err
	}
	if res.StatusCode >= 400 {
		return b, res.StatusCode, fmt.Errorf("http %d", res.StatusCode)
	}
	return bytes.Clone(b), res.StatusCode, nil
}

func (c *Cli) ua() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return uas[c.r.Intn(len(uas))]
}

func retryable(err error, s int) bool {
	if s == http.StatusNotFound {
		return false
	}
	if s == http.StatusTooManyRequests {
		return true
	}
	if s >= 500 && s <= 599 {
		return true
	}
	return err != nil
}
