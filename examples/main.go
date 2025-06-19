package main

import (
	"fmt"
	"github.com/JasonAcar/strenum/strenum"
)

var ProjectTypeEnum = strenum.New("go", "node", "python")

type ProjectType = strenum.Value

// (optional)
const (
	ProjectTypeUnknown = ProjectType{}
)

// convenient constructors
func NewGoProject() ProjectType     { return ProjectTypeEnum.MustParse("go") }
func NewNodeProject() ProjectType   { return ProjectTypeEnum.MustParse("node") }
func NewPythonProject() ProjectType { return ProjectTypeEnum.MustParse("python") }

func ParseProjectType(s string) (ProjectType, error) {
	return ProjectTypeEnum.Parse(s)
}

func AllProjectTypes() []ProjectType {
	return ProjectTypeEnum.All()
}

func AllProjectTypeStrings() []string {
	return ProjectTypeEnum.AllStrings()
}

func main() {
	pt1 := NewGoProject()
	fmt.Printf("Go project type: %s, valid: %t\n", pt1, pt1.IsValid())

	pt2, err := ParseProjectType("node")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Parsed project type: %s, valid %t\n", pt2, pt2.IsValid())
	}

	// invalid case
	pt3, err := ParseProjectType("java")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Parsed project type: %s, valid: %t\n", pt3, pt3.IsValid())
	}

	// List all types
	fmt.Printf("All valid types: %v\n", AllProjectTypeStrings())
}
