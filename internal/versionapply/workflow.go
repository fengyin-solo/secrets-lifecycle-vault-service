package versionapply

import (
	"errors"

	"secretsvault/internal/versionadapter"
)

type Store struct {
	values []string
}

func (s *Store) Values() []string { return append([]string(nil), s.values...) }

func Apply(adapter versionadapter.Adapter, store *Store, value string) error {
	for attempt := 0; attempt < 3; attempt++ {
		store.values = append(store.values, value)
		err := adapter.Apply(value)
		if err == nil {
			return nil
		}
		var transient *versionadapter.TransientError
		if !errors.As(err, &transient) {
			return err
		}
	}
	return adapter.Apply(value)
}
