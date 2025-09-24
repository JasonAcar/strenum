package strenum_test

import (
	"encoding/json"
	"fmt"

	"github.com/JasonAcar/strenum"
)

func Example() {
	// Qualified / "strong" example
	// In real code you'd declare the tag type and spec at package scope.
	// They're local here to keep the example self-contained for pkg.go.dev.
	type PTQTag struct{}
	type ProjectType = strenum.Enum[PTQTag]
	var ProjectTypeSpec = strenum.NewStrongEnum[PTQTag]("ProjectType", "go", "node")

	v := ProjectTypeSpec.Must("go")
	fmt.Println(v)
	// Output:
	// ProjectType.go
}

func ExampleSpec_Parse_qualified() {
	// Qualified / "strong" example
	// In real code you'd declare the tag type and spec at package scope.
	// They're local here to keep the example self-contained for pkg.go.dev.
	type PTQTag struct{}
	type ProjectType = strenum.Enum[PTQTag]
	var ProjectTypeSpec = strenum.NewStrongEnum[PTQTag]("ProjectType", "go", "node")
	v, _ := ProjectTypeSpec.Parse("ProjectType.go")
	fmt.Println(v)
	// Output:
	// ProjectType.go
}

func ExampleEnum_UnmarshalJSON_qualified() {
	// Qualified / "strong" example
	// In real code you'd declare the tag type and spec at package scope.
	// They're local here to keep the example self-contained for pkg.go.dev.
	type PTQTag struct{}
	type ProjectType = strenum.Enum[PTQTag]
	var ProjectTypeSpec = strenum.NewStrongEnum[PTQTag]("ProjectType", "go", "node")
	_ = ProjectTypeSpec // to avoid unused error
	type S struct {
		T ProjectType `json:"t"`
	}
	var s S
	_ = json.Unmarshal([]byte(`{"t": "ProjectType.go"}`), &s)
	fmt.Println(s.T)
	// Output:
	// ProjectType.go
}

func ExampleSpec_Parse_raw() {
	// raw example
	// In real code you'd declare the tag type and spec at package scope.
	// They're local here to keep the example self-contained for pkg.go.dev.
	type MSRawTag struct{}
	type MessageStatus = strenum.Enum[MSRawTag]
	var MessageStatusSpec = strenum.NewEnum[MSRawTag]("MessageStatus", "queued", "pending", "delivered", "failed")
	v, _ := MessageStatusSpec.Parse("delivered")
	fmt.Println(v)
	// Output:
	// delivered
}

func ExampleEnum_UnmarshalJSON_raw() {
	// raw example
	// In real code you'd declare the tag type and spec at package scope.
	// They're local here to keep the example self-contained for pkg.go.dev.
	type MSRawTag struct{}
	type MessageStatus = strenum.Enum[MSRawTag]
	var MessageStatusSpec = strenum.NewEnum[MSRawTag]("MessageStatus", "queued", "pending", "delivered", "failed")
	_ = MessageStatusSpec // to avoid unused error
	type M struct {
		Status MessageStatus `json:"status"`
	}
	var m M
	_ = json.Unmarshal([]byte(`{"status": "queued"}`), &m)
	fmt.Println(m.Status)
	// Output:
	// queued
}
