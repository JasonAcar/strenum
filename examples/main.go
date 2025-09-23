package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"strings"

	"github.com/JasonAcar/strenum"
)

// Example Usage

// 1) define a tag type per enum (phantom type)
type ProjectTypeTag struct{}
type MessageStatusTag struct{}

// 2) (Optional) alias a nice field type name
type ProjectType = strenum.Enum[ProjectTypeTag]
type MessageStatus = strenum.Enum[MessageStatusTag]

// 3) Define the specs once (how you want the output values depends on the constructor you use)
var ProjectTypeSpec = strenum.NewStrongEnum[ProjectTypeTag]("ProjectType", "go", "node", "python")
var MessageStatusSpec = strenum.NewEnum[MessageStatusTag]("MessageStatus", "queued", "pending", "delivered", "failed")

// 4) Use strongly typed fields
type Project struct {
	ProjectType ProjectType `json:"project_type"`
	Repo        string      `json:"repo"`
	Version     string      `json:"version"`
}

type Message struct {
	Status        MessageStatus `json:"status"`
	Body          string        `json:"body"`
	SenderPhone   string        `json:"sender_phone"`
	ReceiverPhone string        `json:"receiver_phone"`
}

var (
	ProjectTypeGo     = ProjectTypeSpec.Must("go")
	ProjectTypeNode   = ProjectTypeSpec.Must("node")
	ProjectTypePython = ProjectTypeSpec.Must("python")
)

func demoJSON() {
	// StrongEnum serializes as "ProjectType.go"
	p := Project{ProjectType: ProjectTypeGo, Repo: "tooling", Version: "1.2.3"}
	b1, _ := json.Marshal(p)
	fmt.Println("project json:", string(b1))

	// Raw enum serializes as "queued"
	m := Message{Status: MessageStatusSpec.Must("queued"), Body: "hello world"}
	b2, _ := json.Marshal(m)
	fmt.Println("message json:", string(b2))

	// Unmarshal accepts qualified
	var p2 Project
	_ = json.Unmarshal([]byte(`{"project_type":"ProjectType.node","repo":"svc","version":"2.0.0"}`), &p2)
	fmt.Println("unmarshalled project:", p2.ProjectType, "raw:", p2.ProjectType.Raw(), "valid:", p2.ProjectType.IsValid())

	// Unmarshal accepts raw too
	var m2 Message
	_ = json.Unmarshal([]byte(`{"status":"delivered","body":"ok"}`), &m2)
	fmt.Println("unmarshalled message:", m2.Status, "raw:", m2.Status.Raw(), "valid:", m2.Status.IsValid())

	// Invalid produces a clear error
	var bad Project
	err := json.Unmarshal([]byte(`{"project_type":"ProjectType.rust"}`), &bad)
	fmt.Println("bad unmarshal error:", err != nil, "err:", err.Error())
}

type EnumFlag[T any] struct {
	Spec  *strenum.Spec[T]
	Value strenum.Enum[T]
}

func (f *EnumFlag[T]) String() string { return f.Value.String() }
func (f *EnumFlag[T]) Set(s string) error {
	v, err := f.Spec.Parse(s)
	if err != nil {
		return err
	}
	f.Value = v
	return nil
}

func demoFlags() {
	var pt EnumFlag[ProjectTypeTag] = EnumFlag[ProjectTypeTag]{Spec: ProjectTypeSpec}
	flag.Var(&pt, "project-type", "one of: "+strings.Join(ProjectTypeSpec.AllStrings(), ", "))
	_ = flag.CommandLine.Parse([]string{"-project-type", "ProjectType.python"})
	fmt.Println("flag value:", pt.Value, "raw:", pt.Value.Raw(), "valid:", pt.Value.IsValid())
}

func demoSQL() {
	var p ProjectType
	_ = p.Scan("ProjectType.node")
	val, _ := p.Value()
	fmt.Printf("scanned => %v, driver.Value => %v\n", p, val)

	var raw MessageStatus
	_ = raw.Scan([]byte("pending"))
	val2, _ := raw.Value()
	fmt.Printf("scanned raw => %v, driver.Value => %v\n", raw, val2)
}

func demoHelpers() {
	fmt.Println("contains node?", ProjectTypeSpec.Contains("node"))
	for _, v := range ProjectTypeSpec.All() {
		fmt.Println("typed:", v, "qualified:", v.Qualified(), "raw:", v.Raw(), "valid:", v.IsValid())
	}
}

func demoRegistry() {
	for _, e := range strenum.RegistryEntries() {
		fmt.Println(e)
	}
}

func demoErrors() {
	_, err1 := ProjectTypeSpec.Parse("MessageStatus.delivered")
	fmt.Println("cross-enum name err:", err1)

	_, err2 := ProjectTypeSpec.Parse("ProjectType.rust")
	fmt.Println("invalid member err:", err2)

	_, err3 := MessageStatusSpec.Parse("sending")
	fmt.Println("invalid raw err:", err3)
}

func main() {
	fmt.Println("------- Registry Example --------")
	demoRegistry()
	fmt.Println("----- JSON Example -------")
	demoJSON()
	fmt.Println("----- Flag Example -------")
	demoFlags()
	fmt.Println("----- SQL Example -------")
	demoSQL()
	fmt.Println("----- Helper Example -------")
	demoHelpers()
	fmt.Println("----- Error Example -------")
	demoErrors()
}
