package openrpc

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"github.com/vmkteam/zenrpc/v2"
	"github.com/vmkteam/zenrpc/v2/smd"
	"github.com/vmkteam/zenrpc/v2/testdata"
)

func TestGenerateOpenRPCSchema(t *testing.T) {
	rpc := zenrpc.NewServer(zenrpc.Options{})
	rpc.Register("catalogue", testdata.CatalogueService{})
	rpc.Register("phonebook", testdata.PhoneBook{})
	rpc.Register("arith", testdata.ArithService{})

	cl := NewClient(rpc.SMD(), "test", "")

	generated, err := cl.Generate()
	if err != nil {
		t.Fatalf("generate openrpc client: %v", err)
	}

	testData, err := os.ReadFile("./testdata/openrpc.json")
	if err != nil {
		t.Fatalf("open test data file: %v", err)
	}

	if !bytes.Equal(generated, testData) {
		t.Fatalf("bad generator output")
	}

	// second run
	generated, err = cl.Generate()
	if err != nil {
		t.Fatalf("generate openrpc client: %v", err)
	}

	if !bytes.Equal(generated, testData) {
		t.Fatalf("bad generator output")
	}
}

// TestFieldContract checks required, null, enum and format of properties and parameters. A type the
// server reads from a request, alone or also used in a reply, has optional pointers and no null.
func TestFieldContract(t *testing.T) {
	statuses := []any{"draft", "published"}
	props := smd.PropertyList{
		{Name: "id", Type: smd.Integer},
		{Name: "status", Type: smd.String, Enum: statuses},
		{Name: "readAt", Type: smd.String, Optional: true, Nullable: true, Format: "date-time"},
		{Name: "note", Type: smd.String, Optional: true, OmitEmpty: true},
		{Name: "legacy", Type: smd.String, Optional: true},
	}
	item := smd.Definition{Type: smd.Object, Properties: props}

	doc := NewSchema(smd.Schema{Services: map[string]smd.Service{
		"a.Get": {
			Parameters: []smd.JSONSchema{{Name: "status", Type: smd.String, Enum: statuses}},
			Returns:    smd.JSONSchema{Type: smd.Object, TypeName: "Item", Definitions: map[string]smd.Definition{"Item": item}},
		},
		"a.Find": {
			Parameters: []smd.JSONSchema{{
				Name: "filter", Type: smd.Object, TypeName: "Filter", Properties: props,
				Definitions: map[string]smd.Definition{"Shared": item},
			}},
			Returns: smd.JSONSchema{Type: smd.Object, TypeName: "Shared", Properties: props},
		},
	}}, "test", "")

	data, err := json.Marshal(doc)
	if err != nil {
		t.Fatalf("marshal openrpc: %v", err)
	}

	var got struct {
		Methods []struct {
			Params []struct {
				Schema struct {
					Enum []any `json:"enum"`
				} `json:"schema"`
			} `json:"params"`
		} `json:"methods"`
		Components struct {
			Schemas map[string]struct {
				Required   []string                   `json:"required"`
				Properties map[string]json.RawMessage `json:"properties"`
			} `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal openrpc: %v", err)
	}

	sch, ok := got.Components.Schemas["Item"]
	if !ok {
		t.Fatalf("schema Item not found")
	}

	if want := []string{"id", "status", "readAt"}; !reflect.DeepEqual(sch.Required, want) {
		t.Fatalf("got required %v, want %v", sch.Required, want)
	}

	for name, want := range map[string]string{
		"status": `{"enum":["draft","published"],"type":"string"}`,
		"readAt": `{"oneOf":[{"type":"string","format":"date-time"},{"type":"null"}]}`,
		"note":   `{"type":"string"}`,
		"legacy": `{"type":"string"}`,
	} {
		if got := string(sch.Properties[name]); got != want {
			t.Fatalf("got %s %s, want %s", name, got, want)
		}
	}

	for _, name := range []string{"Filter", "Shared"} {
		sch, ok := got.Components.Schemas[name]
		if !ok {
			t.Fatalf("schema %s not found", name)
		}

		if want := []string{"id", "status"}; !reflect.DeepEqual(sch.Required, want) {
			t.Fatalf("got %s required %v, want %v", name, sch.Required, want)
		}

		if got, want := string(sch.Properties["readAt"]), `{"type":"string","format":"date-time"}`; got != want {
			t.Fatalf("got %s readAt %s, want %s", name, got, want)
		}
	}

	if got := got.Methods[1].Params[0].Schema.Enum; !reflect.DeepEqual(got, statuses) {
		t.Fatalf("got parameter enum %v, want %v", got, statuses)
	}
}
