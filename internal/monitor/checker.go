package monitor

import (
	"context"
	"net"
	"net/http"
	"time"

	"github.com/apingbos/luhud/internal/store"
)

type Checker interface {
	Check(ctx context.Context, svc *store.Service) *store.ServiceCheckResult
}

type HTTPChecker struct {
	client *http.Client
}

func NewHTTPChecker() *HTTPChecker {
	return &HTTPChecker{
		client: &http.Client{
			// Timeout is handled per request based on service config
		},
	}
}

func (c *HTTPChecker) Check(ctx context.Context, svc *store.Service) *store.ServiceCheckResult {
	start := time.Now()
	
	reqCtx, cancel := context.WithTimeout(ctx, time.Duration(svc.Timeout)*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, "GET", svc.Target, nil)
	if err != nil {
		return &store.ServiceCheckResult{
			ServiceID: svc.ID,
			Status:    store.StatusDown,
			Latency:   time.Since(start).Milliseconds(),
			Error:     err.Error(),
			CheckedAt: start,
		}
	}

	resp, err := c.client.Do(req)
	latency := time.Since(start).Milliseconds()

	if err != nil {
		return &store.ServiceCheckResult{
			ServiceID: svc.ID,
			Status:    store.StatusDown,
			Latency:   latency,
			Error:     err.Error(),
			CheckedAt: start,
		}
	}
	defer resp.Body.Close()

	status := store.StatusHealthy
	if resp.StatusCode >= 400 {
		status = store.StatusDegraded
	}
	if resp.StatusCode >= 500 {
		status = store.StatusDown
	}

	return &store.ServiceCheckResult{
		ServiceID: svc.ID,
		Status:    status,
		Latency:   latency,
		CheckedAt: start,
	}
}

type TCPChecker struct{}

func (c *TCPChecker) Check(ctx context.Context, svc *store.Service) *store.ServiceCheckResult {
	start := time.Now()
	
	dialer := net.Dialer{Timeout: time.Duration(svc.Timeout) * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", svc.Target)
	latency := time.Since(start).Milliseconds()

	if err != nil {
		return &store.ServiceCheckResult{
			ServiceID: svc.ID,
			Status:    store.StatusDown,
			Latency:   latency,
			Error:     err.Error(),
			CheckedAt: start,
		}
	}
	conn.Close()

	return &store.ServiceCheckResult{
		ServiceID: svc.ID,
		Status:    store.StatusHealthy,
		Latency:   latency,
		CheckedAt: start,
	}
}
