package keyloader

import "secretsvault/internal/keyvalidator"

func PrepareMetadata(validationEnabled bool) (map[string]string, error) {
	var metadata map[string]string
	validator := keyvalidator.LoadOptional(validationEnabled)
	if validator != nil {
		if err := validator.Validate(metadata); err != nil {
			return nil, err
		}
	}
	metadata["mode"] = "default"
	return metadata, nil
}
