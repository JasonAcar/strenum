package strenum

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"sync"
)

const UnknownType = ""

type Enum[T any] struct {
	val string
}

type Spec[T any] struct {
	Name           string
	valid          map[string]bool
	allValues      []string
	allTypedValues []Enum[T]
}

var reg sync.Map

// ---- registry helpers ----

func typeKey[T any]() reflect.Type {
	return reflect.TypeOf((*T)(nil)).Elem()
}

func register[T any](sp *Spec[T]) {
	reg.Store(typeKey[T](), sp)
}

func specOf[T any]() *Spec[T] {
	if v, ok := reg.Load(typeKey[T]()); ok {
		return v.(*Spec[T])
	}
	return nil
}

// ---- constructors ----

func NewEnum[T any](name string, values ...string) *Spec[T] {
	valid := make(map[string]bool, len(values)+1)
	valid[UnknownType] = false
	for _, v := range values {
		if v != UnknownType {
			valid[v] = true
		}
	}
	sp := &Spec[T]{
		Name:      name,
		valid:     valid,
		allValues: append([]string(nil), values...),
	}
	register[T](sp)
	return sp
}

func NewStrongEnum[T any](name string, values ...string) *Spec[T] {
	valid := make(map[string]bool, len(values)+1)
	typed := make([]Enum[T], 0, len(values))
	valid[UnknownType] = false
	for _, v := range values {
		if v != UnknownType {
			valid[v] = true
			typed = append(typed, Enum[T]{val: v})
		}
	}
	sp := &Spec[T]{
		Name:           name,
		valid:          valid,
		allValues:      append([]string(nil), values...),
		allTypedValues: typed,
	}
	register[T](sp)
	return sp
}

// ---- spec methods ----

func (sp *Spec[T]) Parse(s string) (Enum[T], error) {
	raw := s
	if i := strings.IndexByte(s, '.'); i >= 0 {
		if s[:i] != sp.Name {
			return Enum[T]{val: UnknownType}, fmt.Errorf("enum %q does not match %q", s[:i], sp.Name)
		}
		raw = s[i+1:]
	}
	if ok := sp.valid[raw]; !ok {
		return Enum[T]{val: UnknownType}, fmt.Errorf("%q is not a valid %s (valid: %v)", raw, sp.Name, sp.allValues)
	}
	return Enum[T]{val: raw}, nil
}

func (sp *Spec[T]) Must(s string) Enum[T] {
	v, err := sp.Parse(s)
	if err != nil {
		panic(err)
	}
	return v
}

func (sp *Spec[T]) All() []Enum[T] {
	if sp.allTypedValues != nil {
		return append([]Enum[T](nil), sp.allTypedValues...)
	}
	out := make([]Enum[T], 0, len(sp.allValues))
	for _, v := range sp.allValues {
		out = append(out, Enum[T]{val: v})
	}
	return out
}

func (sp *Spec[T]) AllStrings() []string {
	return append([]string(nil), sp.allValues...)
}

func (sp Spec[T]) String() string {
	wire := "raw"
	if sp.allTypedValues != nil {
		wire = "qualified"
	}
	return fmt.Sprintf("Spec[%T]{Name:%s, Values:%v, Wire:%s}", *new(T), sp.Name, sp.allValues, wire)
}

// ---- enum methods ----

func (e Enum[T]) Raw() string {
	return e.val
}

func (e Enum[T]) String() string {
	if sp := specOf[T](); sp != nil && sp.allTypedValues != nil {
		return sp.Name + "." + e.val
	}
	return e.val
}

func (e Enum[T]) IsValid() bool {
	if sp := specOf[T](); sp != nil {
		return sp.valid[e.val]
	}
	return false
}

// ---- JSON/text (un)marshal interfaces ----

func (e Enum[T]) MarshalJSON() ([]byte, error) {
	return json.Marshal(e.String())
}

func (e *Enum[T]) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	return e.decodeFromString(s)
}

func (e Enum[T]) MarshalText() ([]byte, error) {
	return []byte(e.String()), nil
}

func (e *Enum[T]) UnmarshalText(b []byte) error {
	return e.decodeFromString(string(b))
}

func (e *Enum[T]) decodeFromString(s string) error {
	if s == "" || s == "null" {
		*e = Enum[T]{}
		return nil
	}
	sp := specOf[T]()
	if sp == nil {
		// no spec registered, accept raw value
		e.val = s
		return nil
	}
	v, err := sp.Parse(s)
	if err != nil {
		return err
	}
	*e = v
	return nil
}

// ---- database/sql interface ----

func (e Enum[T]) Value() (driver.Value, error) {
	return e.String(), nil
}

func (e *Enum[T]) Scan(src any) error {
	switch t := src.(type) {
	case string:
		return e.decodeFromString(t)
	case []byte:
		return e.decodeFromString(string(t))
	case nil:
		*e = Enum[T]{}
		return nil
	default:
		return fmt.Errorf("enum: cannot scan type %T into Enum", src)
	}
}

// ---- utils ----

func (sp *Spec[T]) Contains(s string) bool {
	if sp == nil {
		return false
	}
	ok, exists := sp.valid[s]
	return ok && exists
}

func (e Enum[T]) Qualified() string {
	if sp := specOf[T](); sp != nil && sp.Name != "" {
		return sp.Name + "." + e.val
	}
	return e.val
}

// ---- cross instantiation interface for registry helpers ----

type specIntf interface {
	specName() string
	specAllStrings() []string
	specQualified() bool
}

func (sp *Spec[T]) specName() string         { return sp.Name }
func (sp *Spec[T]) specAllStrings() []string { return append([]string(nil), sp.allValues...) }
func (sp *Spec[T]) specQualified() bool      { return sp.allTypedValues != nil }

// ---- registry reflection helpers ----

type RegistryEntry struct {
	Tag       reflect.Type
	TagShort  string // e.g. "ProjectTypeTag"
	TagFull   string // e.g. "github.com/me/strenum/generic.ProjectTypeTag"
	SpecName  string // e.g. "ProjectType"
	Values    []string
	Qualified bool // if allTypedValues is present and values over-the-wire are "Enum.value"
}

func (e RegistryEntry) String() string {
	wire := "raw"
	if e.Qualified {
		wire = "qualified"
	}
	return fmt.Sprintf("%s -> %s (%s) %v", e.TagShort, e.SpecName, wire, e.Values)
}

func RegistryEntries() []RegistryEntry {
	var out []RegistryEntry
	reg.Range(func(key, value any) bool {
		t := key.(reflect.Type)
		s := value.(specIntf)

		out = append(out, RegistryEntry{
			Tag:       t,
			TagShort:  shortTypeName(t),
			TagFull:   fullTypeName(t),
			SpecName:  s.specName(),
			Values:    s.specAllStrings(),
			Qualified: s.specQualified(),
		})
		return true
	})
	sort.Slice(out, func(i, j int) bool {
		if out[i].SpecName != out[j].SpecName {
			return out[i].SpecName < out[j].SpecName
		}
		return out[i].TagFull < out[j].TagFull
	})
	return out
}

func RegistryKeys() []reflect.Type {
	entries := RegistryEntries()
	keys := make([]reflect.Type, 0, len(entries))
	for _, e := range entries {
		keys = append(keys, e.Tag)
	}
	return keys
}

func RegistrySpecNames() []string {
	entries := RegistryEntries()
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.SpecName)
	}
	return names
}

func TagFields(t reflect.Type) []string {
	if t.Kind() != reflect.Struct {
		return nil
	}
	n := t.NumField()
	names := make([]string, 0, n)
	for i := 0; i < n; i++ {
		names = append(names, t.Field(i).Name)
	}
	return names
}

func shortTypeName(t reflect.Type) string {
	if t == nil {
		return ""
	}
	if t.Name() != "" {
		return t.Name()
	}
	return t.String()
}

func fullTypeName(t reflect.Type) string {
	if t == nil {
		return ""
	}
	if pp := t.PkgPath(); pp != "" && t.Name() != "" {
		return pp + "." + t.Name()
	}
	return t.String()
}
