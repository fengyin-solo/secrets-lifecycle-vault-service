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
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		err := adapter.Apply(value)
		if err == nil {
			// 仅当下游真正接受后再写入，避免拒绝/失败留下脏值。
			store.values = append(store.values, value)
			return nil
		}
		var rejected *versionadapter.RejectedError
		if errors.As(err, &rejected) {
			// 下游拒绝是永久失败：立即返回，且不写入任何值。
			return err
		}
		var transient *versionadapter.TransientError
		if !errors.As(err, &transient) {
			// 非临时失败：立即返回，不重试、不写入。
			return err
		}
		lastErr = err
	}
	return lastErr
}
