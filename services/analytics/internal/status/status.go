// Package status reports which services are ready.
package status

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// timeout is how long a service has to say it is ready.
const timeout = time.Second

const (
	up       = "up"
	down     = "down"
	degraded = "degraded"
)

// Target is a service and the address it is reached at.
type Target struct{ Name, URL string }

// Service is the state of one service.
type Service struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

// Report is the state of all of them: "up" only if each one is.
type Report struct {
	Status   string    `json:"status"`
	Services []Service `json:"services"`
}

// Parse reads a "name=url,name=url" list.
func Parse(list string) ([]Target, error) {
	var targets []Target
	for _, pair := range strings.Split(list, ",") {
		name, address, _ := strings.Cut(strings.TrimSpace(pair), "=")
		parsed, err := url.Parse(address)
		if name == "" || err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			return nil, fmt.Errorf("%q is not name=http://host", pair)
		}
		targets = append(targets, Target{Name: name, URL: address})
	}
	return targets, nil
}

// Checker asks the services whether they are ready.
type Checker struct{ targets []Target }

// NewChecker returns a checker of targets.
func NewChecker(targets []Target) *Checker { return &Checker{targets: targets} }

// Check asks every service at once, so the answer takes one timeout at most.
func (c *Checker) Check(ctx context.Context) Report {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	services := make([]Service, len(c.targets))
	var wg sync.WaitGroup
	for i, target := range c.targets {
		wg.Go(func() { services[i] = Service{Name: target.Name, Status: state(ctx, target.URL)} })
	}
	wg.Wait()

	report := Report{Status: up, Services: services}
	for _, service := range services {
		if service.Status != up {
			report.Status = degraded
		}
	}
	return report
}

func state(ctx context.Context, address string) string {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address+"/readyz", nil)
	if err != nil {
		return down
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return down
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return down
	}
	return up
}
