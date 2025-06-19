package strenum

import (
	"fmt"
)

type Enum struct {
	validValues map[string]bool
	allValues   []string
	unknown     string
}

type Value struct {
	enum  *Enum
	value string
}

func New(values ...string) *Enum {
	validMap := make(map[string]bool, len(values)+1)
	validMap[""] = false
	for _, v := range values {
		validMap[v] = true
	}
	return &Enum{
		validValues: validMap,
		allValues:   values,
		unknown:     "",
	}
}

func NewWithUnknown(unknown string, values ...string) *Enum {
	enum := New(values...)
	enum.unknown = unknown
	enum.validValues[unknown] = false
	return enum
}

func (e *Enum) Parse(s string) (Value, error) {
	v := Value{enum: e, value: s}
	if !v.IsValid() {
		return Value{enum: e, value: e.unknown}, fmt.Errorf("invalid value: %s", s)
	}
	return v, nil
}

func (e *Enum) MustParse(s string) Value {
	v, err := e.Parse(s)
	if err != nil {
		panic(err)
	}
	return v
}

func (e *Enum) All() []Value {
	values := make([]Value, len(e.allValues))
	for i, v := range e.allValues {
		values[i] = Value{enum: e, value: v}
	}
	return values
}

func (e *Enum) AllStrings() []string {
	result := make([]string, len(e.allValues))
	copy(result, e.allValues)
	return result
}

func (e *Enum) Unknown() Value {
	return Value{enum: e, value: e.unknown}
}

func (v Value) IsValid() bool {
	valid, exists := v.enum.validValues[v.value]
	return exists && valid
}

func (v Value) String() string {
	return v.value
}

func (v Value) Equals(other Value) bool {
	return v.enum == other.enum && v.value == other.value
}

func (v Value) MarshalText() ([]byte, error) {
	return []byte(v.value), nil
}

func (v *Value) UnmarshalText(text []byte) error {
	if v.enum == nil {
		return fmt.Errorf("cannot unmarshal into uninitialized enum value")
	}
	parsed, err := v.enum.Parse(string(text))
	if err != nil {
		return err
	}
	*v = parsed
	return nil
}
