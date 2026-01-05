package alert

import (
	"context"
	"log"

	"github.com/apingbos/luhud/internal/store"
)

type Notifier interface {
	Notify(ctx context.Context, svc store.Service, result store.ServiceCheckResult) error
}

type LogNotifier struct{}

func (n *LogNotifier) Notify(ctx context.Context, svc store.Service, result store.ServiceCheckResult) error {
	log.Printf("ALERT: Service %s is %s (Latency: %dms, Error: %s)", 
		svc.Name, result.Status, result.Latency, result.Error)
	return nil
}

type Service struct {
	notifiers []Notifier
}

func NewService() *Service {
	return &Service{
		notifiers: []Notifier{&LogNotifier{}},
	}
}

func (s *Service) HandleAlert(ctx context.Context, svc store.Service, result store.ServiceCheckResult) {
	for _, n := range s.notifiers {
		if err := n.Notify(ctx, svc, result); err != nil {
			log.Printf("Failed to send notification: %v", err)
		}
	}
}
