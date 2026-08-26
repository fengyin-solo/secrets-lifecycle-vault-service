package secretbuild

import "fmt"

type Secret struct {
	ID       string
	Metadata map[string]string
}

func Build(id string, fail bool) (result *Secret, err error) {
	result = &Secret{ID: id}
	defer func() {
		if recovered := recover(); recovered != nil {
			// 构建中途失败：丢弃半成品，绝不把只有 ID 的 Secret 泄漏给调用方。
			result = nil
			err = fmt.Errorf("build secret: %v", recovered)
		}
	}()
	if fail {
		panic("metadata provider unavailable")
	}
	result.Metadata = make(map[string]string)
	result.Metadata["state"] = "ready"
	return result, nil
}
