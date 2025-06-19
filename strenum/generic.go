package strenum

import "fmt"

type StringEnum[T ~string] struct {
	validValues map[string]bool
	allValues   []string
}

func NewGeneric[T ~string](values ...string) *StringEnum[T] {
	validMap := make(map[string]bool, len(values)+1)
	validMap[""] = false
	for _, v := range values {
		validMap[v] = true
	}
	return &StringEnum[T]{
		validValues: validMap,
		allValues:   values,
	}
}

func (e *StringEnum[T]) Parse(s string) (T, error) {
	if !e.validValues[s] && s != "" {
		return T(""), fmt.Errorf("invalid value: %s", s)
	}
	return T(s), nil
}

func (e *StringEnum[T]) IsValid(value T) bool {
	return e.validValues[string(value)]
}

func (e *StringEnum[T]) All() []T {
	result := make([]T, len(e.allValues))
	for i, v := range e.allValues {
		result[i] = T(v)
	}
	return result
}

// Example Generic Usage

/*
type ProjectType string

var ProjectTypeEnum = NewGeneric[ProjectType]("go", "node", "python")

const (
	ProjectTypeUnknown ProjectType = ""
	ProjectTypeGo      ProjectType = "go"
	ProjectTypeNode    ProjectType = "node"
	ProjectTypePython  ProjectType = "python"
)

func (p ProjectType) IsValid() bool {
	return ProjectTypeEnum.IsValid(p)
}
func ParseProjectType(s string) (ProjectType, error) {
	return ProjectTypeEnum.Parse(s)
}
*/
