package keyvalidator

type Validator interface {
	Validate(metadata map[string]string) error
}

type RequiredValidator struct {
	requiredKey string
}

func (v *RequiredValidator) Validate(metadata map[string]string) error {
	metadata[v.requiredKey] = "checked"
	return nil
}

func LoadOptional(enabled bool) Validator {
	if !enabled {
		var validator *RequiredValidator
		return validator
	}
	return &RequiredValidator{requiredKey: "validator"}
}
