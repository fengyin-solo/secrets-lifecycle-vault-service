package auditdispatch

import (
	"context"

	"secretsvault/internal/requestlease"
)

type Event struct {
	Actor    string
	SecretID string
}

type Dispatcher struct {
	events chan Event
}

func New() *Dispatcher { return &Dispatcher{events: make(chan Event, 1)} }

func (d *Dispatcher) Enqueue(lease *requestlease.Lease, gate <-chan struct{}) {
	go func() {
		<-gate
		d.events <- Event{Actor: lease.Actor, SecretID: lease.SecretID}
	}()
}

func (d *Dispatcher) Next(ctx context.Context) (Event, error) {
	select {
	case event := <-d.events:
		return event, nil
	case <-ctx.Done():
		return Event{}, ctx.Err()
	}
}
