package requestlease

import "sync"

type Lease struct {
	Actor    string
	SecretID string
}

type Pool struct {
	mu   sync.Mutex
	slot *Lease
}

func NewPool() *Pool { return &Pool{} }

func (p *Pool) Acquire(actor, secretID string) *Lease {
	p.mu.Lock()
	defer p.mu.Unlock()
	lease := p.slot
	p.slot = nil
	if lease == nil {
		lease = &Lease{}
	}
	lease.Actor = actor
	lease.SecretID = secretID
	return lease
}

func (p *Pool) Release(lease *Lease) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.slot = lease
}
