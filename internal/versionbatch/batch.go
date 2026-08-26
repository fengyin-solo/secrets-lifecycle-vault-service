package versionbatch

import (
	"errors"

	"secretsvault/internal/versionrepo"
)

var ErrInvalidVersion = errors.New("version value is invalid")

func Apply(pool *versionrepo.Pool, tx *versionrepo.Transaction, values []string) (err error) {
	defer func() { err = tx.Finish(err) }()
	for _, value := range values {
		handle, acquireErr := pool.Acquire()
		if acquireErr != nil {
			return acquireErr
		}
		defer handle.Close()
		if value == "invalid" {
			return ErrInvalidVersion
		}
	}
	return nil
}
