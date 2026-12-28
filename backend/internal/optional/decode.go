package optional

import (
	"encoding/json"
	"errors"
	"reflect"
)

// JSONField binds a JSON object key to an *optional.Value destination.
type JSONField struct {
	Name   string
	Target any
}

// Field binds a JSON key name to a pointer to optional.Value[T].
// Taking *Value[T] enforces at compile time that callers pass a valid target.
func Field[T any](name string, target *Value[T]) JSONField {
	return JSONField{
		Name:   name,
		Target: target,
	}
}

// UnmarshalObject decodes only the listed keys of a JSON object, rejecting a
// top-level JSON null and annotating *json.UnmarshalTypeError with the failing
// wire field path.
func UnmarshalObject(data []byte, fields ...JSONField) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if raw == nil {
		return &json.UnmarshalTypeError{Value: "null", Type: reflect.TypeOf(raw)}
	}

	for _, f := range fields {
		val, present := raw[f.Name]
		if !present {
			continue
		}
		if err := json.Unmarshal(val, f.Target); err != nil {
			var typeErr *json.UnmarshalTypeError
			if errors.As(err, &typeErr) {
				annotated := *typeErr
				if annotated.Field != "" {
					annotated.Field = f.Name + "." + annotated.Field
				} else {
					annotated.Field = f.Name
				}
				return &annotated
			}
			return err
		}
	}
	return nil
}
