package optional

import (
	"bytes"
	"encoding/json"
)

// Value represents a tri-state field for partial updates:
//   - Zero value: omitted (IsSet == false)
//   - Null:       explicitly cleared (IsSet == true, IsNil == true)
//   - Some(v):    explicitly set (IsSet == true, IsNil == false, HasValue == true)
//
// Do not wrap Value in a pointer (*Value[T]) or put a pointer inside it
// (Value[*T])—both break the tri-state contract.
type Value[T any] struct {
	set   bool
	isNil bool
	value T
}

// Some creates an explicitly set non-null Value.
func Some[T any](v T) Value[T] {
	return Value[T]{
		set:   true,
		value: v,
	}
}

// Nil creates an explicitly nulled Value (distinct from None / omitted).
func Nil[T any]() Value[T] {
	return Value[T]{
		set:   true,
		isNil: true,
	}
}

// None creates an omitted Value (equivalent to the zero value).
func None[T any]() Value[T] {
	return Value[T]{}
}

// IsSet reports whether the field was explicitly provided (either null or a value).
func (v Value[T]) IsSet() bool {
	return v.set
}

// IsNil reports whether the field was explicitly set to JSON null (not omitted).
func (v Value[T]) IsNil() bool {
	return v.set && v.isNil
}

// HasValue reports whether the field was explicitly set to a non-null value.
func (v Value[T]) HasValue() bool {
	return v.set && !v.isNil
}

// IsZero lets `json:",omitzero"` omit unset fields when marshaling
// while still emitting explicit `null` and zero values (0, "", false, []).
func (v Value[T]) IsZero() bool {
	return !v.set
}

// Get returns (value, true) only when the field is set and non-null.
func (v Value[T]) Get() (T, bool) {
	if !v.set || v.isNil {
		var zero T
		return zero, false
	}
	return v.value, true
}

// Unwrap exposes the underlying value for validator.RegisterCustomTypeFunc.
// Returns a typed nil pointer (*T)(nil) when omitted or explicitly null so
// omitnil skips downstream rules while callValidationEvenIfNull rules still run.
func (v Value[T]) Unwrap() any {
	if !v.set || v.isNil {
		var nilPtr *T
		return nilPtr
	}
	return v.value
}

// ValueOr returns the underlying value when set and non-null, or fallback otherwise.
func (v Value[T]) ValueOr(fallback T) T {
	if !v.set || v.isNil {
		return fallback
	}
	return v.value
}

// Ptr returns a pointer to a copy of the value when set and non-null, or nil otherwise.
// Use only after you have already handled IsSet/IsNil—it collapses omitted and null.
func (v Value[T]) Ptr() *T {
	if !v.set || v.isNil {
		return nil
	}
	val := v.value
	return &val
}

// UnmarshalJSON distinguishes explicit JSON null from omitted keys.
// Go's encoding/json skips calling UnmarshalJSON entirely when a key is omitted.
func (v *Value[T]) UnmarshalJSON(data []byte) error {
	var zero T
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		v.set = true
		v.isNil = true
		v.value = zero
		return nil
	}

	var decoded T
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	v.set = true
	v.isNil = false
	v.value = decoded
	return nil
}

// MarshalJSON preserves explicit nulls while delegating non-null values to T.
// Pair struct fields with `json:"name,omitzero"` so omitted fields are dropped.
func (v Value[T]) MarshalJSON() ([]byte, error) {
	if !v.set || v.isNil {
		return []byte("null"), nil
	}
	return json.Marshal(v.value)
}

// Map transforms the inner value when present while preserving omitted and null states.
func Map[T, U any](v Value[T], fn func(T) U) Value[U] {
	if !v.set {
		return None[U]()
	}
	if v.isNil {
		return Nil[U]()
	}
	return Some(fn(v.value))
}

// MapErr is like Map, for fallible conversions (e.g., raw DTO -> domain value object).
func MapErr[T, U any](v Value[T], fn func(T) (U, error)) (Value[U], error) {
	if !v.set {
		return None[U](), nil
	}
	if v.isNil {
		return Nil[U](), nil
	}
	out, err := fn(v.value)
	if err != nil {
		return None[U](), err
	}
	return Some(out), nil
}
