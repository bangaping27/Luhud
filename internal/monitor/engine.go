package monitor

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/apingbos/luhud/internal/alert"
	"github.com/apingbos/luhud/internal/store"
)

type Engine struct {
	store    store.Store
	alert    *alert.Service
	checkers map[store.ServiceType]Checker
	mu       sync.RWMutex
	stopChan chan struct{}
}

func NewEngine(s store.Store, a *alert.Service) *Engine {
	return &Engine{
		store: s,
		alert: a,
		checkers: map[store.ServiceType]Checker{
			store.TypeHTTP: NewHTTPChecker(),
			store.TypeTCP:  &TCPChecker{},
		},
		stopChan: make(chan struct{}),
	}
}

func (e *Engine) Start(ctx context.Context) {
	ticker := time.NewTicker(10 * time.Second) // Check for new/updated services every 10s
	defer ticker.Stop()

	log.Println("Monitor Engine started")

	// Map to track running tickers for each service
	activeServices := make(map[string]context.CancelFunc)

	for {
		select {
		case <-ctx.Done():
			log.Println("Monitor Engine stopping...")
			return
		case <-ticker.C:
			services, err := e.store.ListServices(ctx)
			if err != nil {
				log.Printf("Error listing services: %v", err)
				continue
			}

			// Simple sync: start goroutines for new services, cancel old ones
			// For a real prod system, we'd compare version/updated_at
			currentIDs := make(map[string]bool)
			for _, s := range services {
				if !s.IsEnabled {
					continue
				}
				idStr := s.ID.String()
				currentIDs[idStr] = true

				if _, running := activeServices[idStr]; !running {
					svcCtx, cancel := context.WithCancel(ctx)
					activeServices[idStr] = cancel
					go e.runServiceCheckLoop(svcCtx, s)
				}
			}

			// Stop services that are no longer in the DB or disabled
			for id, cancel := range activeServices {
				if !currentIDs[id] {
					cancel()
					delete(activeServices, id)
				}
			}
		}
	}
}

func (e *Engine) runServiceCheckLoop(ctx context.Context, svc store.Service) {
	interval := time.Duration(svc.Interval) * time.Second
	if interval < time.Second {
		interval = 60 * time.Second
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	log.Printf("Starting check loop for service: %s (%s)", svc.Name, svc.Target)

	// Run initial check
	e.performCheck(ctx, svc)

	for {
		select {
		case <-ctx.Done():
			log.Printf("Stopping check loop for service: %s", svc.Name)
			return
		case <-ticker.C:
			e.performCheck(ctx, svc)
		}
	}
}

func (e *Engine) performCheck(ctx context.Context, svc store.Service) {
	checker, ok := e.checkers[svc.Type]
	if !ok {
		log.Printf("No checker for type %s", svc.Type)
		return
	}

	result := checker.Check(ctx, &svc)

	// Record result
	if err := e.store.RecordCheckResult(ctx, result); err != nil {
		log.Printf("Failed to record result for %s: %v", svc.Name, err)
	}

	// Update service status if it changed
	if result.Status != svc.LastStatus {
		if err := e.store.UpdateServiceStatus(ctx, svc.ID, result.Status, result.CheckedAt); err != nil {
			log.Printf("Failed to update status for %s: %v", svc.Name, err)
		}
		
		// Trigger alerts if status is not healthy
		if result.Status != store.StatusHealthy {
			e.alert.HandleAlert(ctx, svc, *result)
		}
	}
}
