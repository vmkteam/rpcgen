package dart

import (
	"bytes"
	"flag"
	"os"
	"reflect"
	"testing"

	"github.com/vmkteam/zenrpc/v2"
	"github.com/vmkteam/zenrpc/v2/smd"
	"github.com/vmkteam/zenrpc/v2/testdata"
)

var update = flag.Bool("update", false, "update .dart files")

func newSchema(namespace string, service zenrpc.Invoker) smd.Schema {
	rpc := zenrpc.NewServer(zenrpc.Options{})
	rpc.Register(namespace, service)
	return rpc.SMD()
}

// typesSchema covers types which zenrpc testdata doesn't have.
var typesSchema = smd.Schema{
	Services: map[string]smd.Service{
		"types.Any": {
			Returns: smd.JSONSchema{Type: smd.Object, Optional: true},
		},
		"types.AnyList": {
			Returns: smd.JSONSchema{Type: smd.Array, Items: map[string]string{"type": smd.Object}},
		},
		"types.Get": {
			Parameters: []smd.JSONSchema{
				{Name: "filter", Type: smd.Object},
				{Name: "in", Type: smd.String, Optional: true, Description: "reserved word"},
				{Name: "sort", Type: smd.Object, Optional: true},
			},
			Returns: smd.JSONSchema{
				Type:     smd.Object,
				TypeName: "Item",
				Properties: smd.PropertyList{
					{Name: "active", Type: smd.Boolean},
					{Name: "attrs", Type: smd.Object, Description: "Go map or any"},
					{Name: "extra", Type: smd.Object, Optional: true},
					{Name: "history", Type: smd.Array, Items: map[string]string{"type": smd.Object}},
					{Name: "new", Type: smd.String, Description: "reserved word"},
					{Name: "origin", Type: smd.Object, Ref: "#/definitions/geo.Point10"},
					{Name: "price", Type: smd.Float},
					{Name: "props", Type: smd.Object, Optional: true, Description: "member of Equatable"},
					{Name: "raw", Type: smd.Object, Ref: "#/definitions/json.RawMessage", Description: "definition without properties"},
					{Name: "raws", Type: smd.Array, Items: map[string]string{"$ref": "#/definitions/json.RawMessage"}},
					{Name: "route", Type: smd.Array, Items: map[string]string{"$ref": "#/definitions/geo.Point10"}},
				},
				Definitions: map[string]smd.Definition{
					"geo.Point10":     {Type: smd.Object, Properties: smd.PropertyList{{Name: "x", Type: smd.Integer}}},
					"json.RawMessage": {Type: smd.Object},
				},
			},
			Errors: map[int]string{404: "not found", -32603: "internal\nerror", 0: "", 400: "bad request"},
		},
		// zenrpc returns TypeName of geo.Point10 without zero and dot
		"types.Origin": {
			Returns: smd.JSONSchema{
				Type:       smd.Object,
				TypeName:   smd.TypeName("geo.Point10", smd.Object),
				Properties: smd.PropertyList{{Name: "x", Type: smd.Integer}},
			},
		},
	},
}

func TestGenerateDartClient(t *testing.T) {
	tests := []struct {
		part   string
		schema smd.Schema
	}{
		{part: "client", schema: newSchema("catalogue", testdata.CatalogueService{})},
		{part: "arith", schema: newSchema("arith", testdata.ArithService{})},
		{part: "print", schema: newSchema("print", testdata.PrintService{})},
		{part: "types", schema: typesSchema},
	}

	for _, tt := range tests {
		t.Run(tt.part, func(t *testing.T) {
			generated, err := NewClient(tt.schema, Settings{Part: tt.part}).Generate()
			if err != nil {
				t.Fatalf("generate dart client: %v", err)
			}

			golden := "./testdata/" + tt.part + ".dart"
			if *update {
				if err = os.WriteFile(golden, generated, 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}

			testData, err := os.ReadFile(golden)
			if err != nil {
				t.Fatalf("open test data file: %v", err)
			}

			// cut first line with version from comparison
			_, generatedBody, _ := bytes.Cut(generated, []byte{'\n'})
			_, testDataBody, _ := bytes.Cut(testData, []byte{'\n'})

			if !bytes.Equal(generatedBody, testDataBody) {
				t.Fatalf("bad generator output for %s, run go test ./dart -update and check the diff", golden)
			}
		})
	}
}

// TypeMapper gets the full schema and the names as they are in SMD.
func TestTypeMapper(t *testing.T) {
	type call struct {
		schema   smd.JSONSchema
		dartType string
	}

	days := map[string]string{"$ref": "#/definitions/civil.Date"}
	definitions := map[string]smd.Definition{"civil.Date": {Type: smd.Object}}
	schema := smd.Schema{
		Services: map[string]smd.Service{
			"calendar.Get": {
				Returns: smd.JSONSchema{
					Type:     smd.Object,
					TypeName: "Calendar",
					Properties: smd.PropertyList{
						{Name: "days", Type: smd.Array, Items: days, Definitions: definitions},
						{Name: "start", Type: smd.Object, Ref: "#/definitions/civil.Date"},
						{Name: "tags", Type: smd.Object},
					},
				},
			},
		},
	}

	got := map[string]call{}
	mapper := func(in smd.JSONSchema, p Parameter) Parameter {
		if in.Name != "" {
			got[in.Name] = call{schema: in, dartType: p.Type}
		}
		if in.TypeName == "civil.Date" {
			p.Type = String
		}
		return p
	}

	g := NewClient(schema, Settings{TypeMapper: mapper})
	calendar := g.newMethod("calendar.Get", schema.Services["calendar.Get"]).Returns

	want := map[string]call{
		"days":  {schema: smd.JSONSchema{Name: "days", Type: smd.Array, TypeName: "List<civil.Date>", Items: days, Definitions: definitions}, dartType: "List<civil.Date>"},
		"start": {schema: smd.JSONSchema{Name: "start", Type: smd.Object, TypeName: "civil.Date"}, dartType: "civil.Date"},
		"tags":  {schema: smd.JSONSchema{Name: "tags", Type: smd.Object, TypeName: Void}, dartType: Void},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("mapper calls:\n got %+v\nwant %+v", got, want)
	}

	types := map[string]string{}
	for _, p := range calendar.Properties {
		types[p.Name] = p.Type
	}
	wantTypes := map[string]string{"days": "List<CivilDate>", "start": String, "tags": Map}
	if !reflect.DeepEqual(types, wantTypes) {
		t.Errorf("types: got %v, want %v", types, wantTypes)
	}
}

func TestParameterZeroValue(t *testing.T) {
	tests := []struct {
		param Parameter
		want  string
	}{
		{param: Parameter{Type: Int}, want: "0"},
		{param: Parameter{Type: Double}, want: "0.0"},
		{param: Parameter{Type: String}, want: "''"},
		{param: Parameter{Type: Bool}, want: "false"},
		{param: Parameter{Type: "List<int>"}, want: "[]"},
		{param: Parameter{Type: Map}, want: "{}"},
		{param: Parameter{Type: "Map<String, String>"}, want: "{}"},
		{param: Parameter{Type: "Group"}, want: ""},
		{param: Parameter{Type: Int, Optional: true}, want: ""},
		{param: Parameter{Type: "List<int>", Optional: true}, want: ""},
	}
	for _, tt := range tests {
		if got := tt.param.ZeroValue(); got != tt.want {
			t.Errorf("%+v: got %q, want %q", tt.param, got, tt.want)
		}
	}
}

// A type is empty only if it has no properties in every method: definitions from different packages may share a name.
func TestEmptyObjects(t *testing.T) {
	filled := smd.PropertyList{{Name: "id", Type: smd.Integer}}
	schema := smd.Schema{
		Services: map[string]smd.Service{
			"a.Get": {Returns: smd.JSONSchema{Type: smd.Object, TypeName: "Item"}},
			"b.Get": {Returns: smd.JSONSchema{Type: smd.Object, TypeName: "Item", Properties: filled}},
			"c.Get": {
				Parameters: []smd.JSONSchema{{Name: "raw", Type: smd.Object, TypeName: "Raw"}, {Name: "any", Type: smd.Object}},
				Returns:    smd.JSONSchema{Type: smd.Array, Definitions: map[string]smd.Definition{"Item": {Type: smd.Object}}},
			},
		},
	}

	want := map[string]bool{"Item": false, "Raw": true}
	if got := emptyObjects(schema); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
