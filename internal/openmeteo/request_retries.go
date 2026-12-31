package openmeteo

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net"
	"net/http"
	"strconv"
	"time"
)

// ErrNoAnswer marks a request that Open-Meteo never answered: it was not reached, it timed out, or
// it sent a 429 or 5xx. The same request run later can pass, so the command exits 4 on it.
var ErrNoAnswer = errors.New("no answer")

// RequestAttempts is how many times a read is tried in all.
const RequestAttempts = 3

const (
	longestPause = 20 * time.Second
	// largestAnswer bounds how much of an answer is read.
	largestAnswer = 4 << 20
)

// pauseBeforeRetry is how long the transport waits before the attempt after attempt.
var pauseBeforeRetry = randomPause

// NewClient is an http.Client that tries a read again where Open-Meteo gave no answer. Its timeout
// spans every attempt, so one deadline bounds the request.
func NewClient(timeout time.Duration) *http.Client {
	return &http.Client{Timeout: timeout, Transport: retryingTransport{next: http.DefaultTransport}}
}

// retryingTransport tries a GET again on a failure to reach the server, an answer cut short, or a
// 429, 502, 503 or 504, for RequestAttempts in all. Any other answer is the server's, and is final.
// Every answer is read whole here, so one cut short is a failure of the request rather than a
// decode error.
type retryingTransport struct{ next http.RoundTripper }

func (t retryingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	for attempt := 1; ; attempt++ {
		resp, err := t.next.RoundTrip(req)
		if err == nil {
			if err = readWhole(resp); err != nil {
				resp = nil
			}
		}
		if attempt == RequestAttempts || req.Method != http.MethodGet || !worthRetrying(resp, err) {
			if err != nil && attempt > 1 {
				err = &exhausted{err: err, attempts: attempt}
			}
			return resp, err
		}
		pause := pauseBeforeRetry(attempt, resp)
		if resp != nil {
			_ = resp.Body.Close()
		}
		select {
		case <-time.After(pause):
		case <-req.Context().Done():
			return nil, &exhausted{err: req.Context().Err(), attempts: attempt}
		}
		req = req.Clone(req.Context())
	}
}

// exhausted is the last failure of a request that was tried more than once.
type exhausted struct {
	err      error
	attempts int
}

func (e *exhausted) Error() string { return e.err.Error() }
func (e *exhausted) Unwrap() error { return e.err }

// attemptsOf is how many times the request behind err was tried.
func attemptsOf(err error) int {
	var e *exhausted
	if errors.As(err, &e) {
		return e.attempts
	}
	return 1
}

// answerCutShort is a body that broke after its status arrived.
type answerCutShort struct{ error }

func (c answerCutShort) Unwrap() error { return c.error }

func readWhole(resp *http.Response) error {
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, largestAnswer))
	if err != nil {
		return answerCutShort{fmt.Errorf("read Open-Meteo's answer: %w", err)}
	}
	resp.Body = io.NopCloser(bytes.NewReader(body))
	return nil
}

func worthRetrying(resp *http.Response, err error) bool {
	if err != nil {
		return unreachable(err)
	}
	switch resp.StatusCode {
	case http.StatusTooManyRequests, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return true
	}
	return false
}

// unreachable is a closed list of failures to get an answer: a name that did not resolve, a
// connection refused or reset, a timeout, and an answer cut short. A bad certificate is not on it,
// because a retry gets the same certificate.
func unreachable(err error) bool {
	var (
		lookup  *net.DNSError
		network *net.OpError
		cut     answerCutShort
		timeout interface{ Timeout() bool }
	)
	return errors.As(err, &lookup) || errors.As(err, &network) || errors.As(err, &cut) ||
		errors.Is(err, context.DeadlineExceeded) || errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) ||
		(errors.As(err, &timeout) && timeout.Timeout())
}

// noAnswerStatus is a status that says the server could not answer now.
func noAnswerStatus(status int) bool {
	return status == http.StatusTooManyRequests || status >= http.StatusInternalServerError
}

// randomPause waits what the server's Retry-After says, or else a random fraction of 2^(attempt-1)
// seconds, as the AWS CLI's standard mode does.
func randomPause(attempt int, resp *http.Response) time.Duration {
	if resp != nil {
		if seconds, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil && seconds >= 0 {
			return min(time.Duration(seconds)*time.Second, longestPause)
		}
	}
	window := time.Second << (attempt - 1)
	return min(time.Duration(rand.Int64N(int64(window))), longestPause)
}
