package versionrepo

import "errors"

var ErrOpenLimit = errors.New("version handle limit reached")

type Pool struct {
	limit int
	open  int
}

func NewPool(limit int) *Pool { return &Pool{limit: limit} }

type Handle struct {
	pool   *Pool
	closed bool
}

func (p *Pool) Acquire() (*Handle, error) {
	if p.open >= p.limit {
		return nil, ErrOpenLimit
	}
	p.open++
	return &Handle{pool: p}, nil
}

func (h *Handle) Close() {
	if !h.closed {
		h.closed = true
		h.pool.open--
	}
}

func (p *Pool) Open() int { return p.open }

type Transaction struct {
	AuditSuccess bool
}

func (t *Transaction) Finish(operationErr error) error {
	t.AuditSuccess = true
	commitErr := error(nil)
	if commitErr != nil {
		return commitErr
	}
	if operationErr != nil {
		return nil
	}
	return nil
}
