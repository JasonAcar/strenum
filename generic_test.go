package strenum_test

import (
	"encoding/json"
	"fmt"

	"github.com/JasonAcar/strenum"
)

// Qualified / "strong" example
type PTQTag struct{}
type ProjectType = strenum.Enum[PTQTag]

var ProjectTypeSpec = strenum.NewStrongEnum[PTQTag]("ProjectType", "go", "node")

func Example() {
	v := ProjectTypeSpec.Must("go")
	fmt.Println(v)
	// Output:
	// ProjectType.go
}

func ExampleSpec_Parse_qualified() {
	v, _ := ProjectTypeSpec.Parse("ProjectType.go")
	fmt.Println(v)
	// Output:
	// ProjectType.go
}

func ExampleEnum_UnmarshalJSON_qualified() {
	type S struct {
		T ProjectType `json:"t"`
	}
	var s S
	_ = json.Unmarshal([]byte(`{"t": "ProjectType.go"}`), &s)
	fmt.Println(s.T)
	// Output:
	// ProjectType.go
}

// raw example
type MSRawTag struct{}
type MessageStatus = strenum.Enum[MSRawTag]

var MessageStatusSpec = strenum.NewEnum[MSRawTag]("MessageStatus", "queued", "pending", "delivered", "failed")

func ExampleSpec_Parse_raw() {
	v, _ := MessageStatusSpec.Parse("delivered")
	fmt.Println(v)
	// Output:
	// delivered
}

func ExampleEnum_UnmarshalJSON_raw() {
	type M struct {
		Status MessageStatus `json:"status"`
	}
	var m M
	_ = json.Unmarshal([]byte(`{"status": "queued"}`), &m)
	fmt.Println(m.Status)
	// Output:
	// queued
}
