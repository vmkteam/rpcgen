package asyncapi

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/vmkteam/zenrpc/v2/smd"
)

func newTestSchema(t *testing.T, schema smd.Schema, settings Settings) Document {
	t.Helper()

	doc, err := NewSchema(schema, settings)
	if err != nil {
		t.Fatalf("generate asyncapi schema: %v", err)
	}

	return doc
}

func message(t *testing.T, doc Document, key string) *Message {
	t.Helper()

	msg, ok := doc.Channels[defaultChannelName].Messages[key]
	if !ok {
		t.Fatalf("message %s not found", key)
	}

	return msg
}

func property(t *testing.T, schema *Schema, name string) *Schema {
	t.Helper()

	prop, ok := schema.Properties.Get(name)
	if !ok {
		t.Fatalf("property %s not found in %s", name, schema.Title)
	}

	return prop
}

func component(t *testing.T, doc Document, name string) *Schema {
	t.Helper()

	if doc.Components == nil {
		t.Fatalf("document has no components")
	}

	sch, ok := doc.Components.Schemas.Get(name)
	if !ok {
		t.Fatalf("schema %s not found", name)
	}

	return sch
}

func typeJSON(t *testing.T, schema *Schema) string {
	t.Helper()

	data, err := json.Marshal(schema.Type)
	if err != nil {
		t.Fatalf("marshal type: %v", err)
	}

	return string(data)
}

// TestResponseIDIsNullable checks that a reply may come with id: null, as zenrpc answers a parse
// error or an invalid request, while a request still requires id.
func TestResponseIDIsNullable(t *testing.T) {
	doc := newTestSchema(t, smd.Schema{Services: map[string]smd.Service{
		"a.Get": {Returns: smd.JSONSchema{Type: smd.Integer}},
	}}, Settings{})

	if got := typeJSON(t, property(t, message(t, doc, "a_Get_response").Payload, "id")); got != `["integer","string","null"]` {
		t.Fatalf("got response id type %s, want [integer, string, null]", got)
	}

	request := message(t, doc, "a_Get").Payload
	if got := typeJSON(t, property(t, request, "id")); got != `["integer","string"]` {
		t.Fatalf("got request id type %s, want [integer, string]", got)
	}

	if !reflect.DeepEqual(request.Required, []string{"jsonrpc", "id", "method"}) {
		t.Fatalf("got request required %v, want id among them", request.Required)
	}
}

// TestNotificationMethod checks that a method marked by Notifications is sent without id and gets
// no reply, while another method without a result keeps its reply.
func TestNotificationMethod(t *testing.T) {
	param := smd.JSONSchema{Name: "typing", Type: smd.Boolean}
	doc := newTestSchema(t, smd.Schema{Services: map[string]smd.Service{
		"a.Typing": {Parameters: []smd.JSONSchema{param}},
		"a.Rate":   {Parameters: []smd.JSONSchema{{Name: "rating", Type: smd.Integer}}},
	}}, Settings{Notifications: func(method string) bool { return method == "a.Typing" }})

	op, ok := doc.Operations["send_a_Typing"]
	if !ok {
		t.Fatalf("operation send_a_Typing not found")
	}

	if op.Reply != nil {
		t.Fatalf("notification has a reply")
	}

	if _, ok := doc.Channels[defaultChannelName].Messages["a_Typing_response"]; ok {
		t.Fatalf("notification has a response message")
	}

	payload := message(t, doc, "a_Typing").Payload
	if _, ok := payload.Properties.Get("id"); ok {
		t.Fatalf("notification payload has id")
	}

	if !reflect.DeepEqual(payload.Required, []string{"jsonrpc", "method", "params"}) {
		t.Fatalf("got notification required %v, want jsonrpc, method, params", payload.Required)
	}

	if doc.Operations["send_a_Rate"].Reply == nil {
		t.Fatalf("a method without a result lost its reply")
	}
}

// TestNotificationWithResult checks that a method returning a value can not be a notification: the
// value would never reach the client.
func TestNotificationWithResult(t *testing.T) {
	_, err := NewSchema(smd.Schema{Services: map[string]smd.Service{
		"a.Get": {Returns: smd.JSONSchema{Type: smd.Integer}},
	}}, Settings{Notifications: func(string) bool { return true }})

	if err == nil {
		t.Fatalf("got no error, want a notification with a result to fail")
	}

	if !strings.Contains(err.Error(), "a.Get") {
		t.Fatalf("got error %q, want the method name in it", err)
	}
}

// TestMethodErrors checks that declared method errors become a closed list of codes together with
// the protocol codes zenrpc answers with, and that a method without declarations keeps an open code.
func TestMethodErrors(t *testing.T) {
	doc := newTestSchema(t, smd.Schema{Services: map[string]smd.Service{
		"a.Typing": {Errors: map[int]string{500: "internal error", 404: "no active dialog"}},
		"a.Ping":   {},
	}}, Settings{})

	response := message(t, doc, "a_Typing_response")
	if strings.Contains(response.Description, "| code |") {
		t.Fatalf("errors are still a markdown table: %q", response.Description)
	}

	code := property(t, property(t, response.Payload, "error"), "code")

	type codeDesc struct {
		Code        any
		Description string
	}

	got := make([]codeDesc, 0, len(code.OneOf))
	for _, one := range code.OneOf {
		got = append(got, codeDesc{one.Const, one.Description})
	}

	want := []codeDesc{
		{-32700, "Parse error"},
		{-32603, "Internal error"},
		{-32602, "Invalid params"},
		{-32601, "Method not found"},
		{-32600, "Invalid Request"},
		{-32000, "Server error"},
		{404, "no active dialog"},
		{500, "internal error"},
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got codes %v, want %v", got, want)
	}

	if ref := property(t, message(t, doc, "a_Ping_response").Payload, "error").Ref; ref != componentPrefix+errorSchemaName {
		t.Fatalf("got error ref %q, want %s for a method without declared errors", ref, errorSchemaName)
	}

	if open := property(t, component(t, doc, errorSchemaName), "code"); len(open.OneOf) != 0 {
		t.Fatalf("shared error code is closed: %v", open.OneOf)
	}
}

// TestServerErrors checks that codes the server answers any method with join the closed list of
// every method that declares errors, that a code declared by both keeps both descriptions, and that a
// method without declarations keeps an open code.
func TestServerErrors(t *testing.T) {
	doc := newTestSchema(t, smd.Schema{Services: map[string]smd.Service{
		"a.Get":  {Errors: map[int]string{404: "not found", 401: "token expired"}},
		"a.Ping": {},
	}}, Settings{Errors: map[int]string{401: "unauthorized", 403: "forbidden"}})

	code := property(t, property(t, message(t, doc, "a_Get_response").Payload, "error"), "code")

	got := make(map[any]string, len(code.OneOf))
	for _, one := range code.OneOf {
		got[one.Const] = one.Description
	}

	for c, want := range map[int]string{401: "unauthorized; token expired", 403: "forbidden", 404: "not found", -32600: "Invalid Request"} {
		if desc, ok := got[c]; !ok || desc != want {
			t.Fatalf("got code %d with %q (listed: %v), want %q", c, desc, ok, want)
		}
	}

	if ref := property(t, message(t, doc, "a_Ping_response").Payload, "error").Ref; ref != componentPrefix+errorSchemaName {
		t.Fatalf("got error ref %q, want %s for a method without declared errors", ref, errorSchemaName)
	}
}

// TestPresence checks how Optional, Nullable and OmitEmpty of zenrpc map to required and null: a
// reply follows the flags, while a type the server reads from a request, alone or also used in a
// reply, accepts a missing key and null for a pointer.
func TestPresence(t *testing.T) {
	props := smd.PropertyList{
		{Name: "id", Type: smd.Integer},
		{Name: "tags", Type: smd.Array, OmitEmpty: true, Items: map[string]string{"type": smd.String}},
		{Name: "readAt", Type: smd.String, Optional: true, Nullable: true},
		{Name: "note", Type: smd.String, Optional: true, OmitEmpty: true},
		{Name: "legacy", Type: smd.String, Optional: true},
	}
	def := smd.Definition{Type: smd.Object, Properties: props}

	doc := newTestSchema(t, smd.Schema{Services: map[string]smd.Service{
		"a.Get": {Returns: smd.JSONSchema{
			Type: smd.Object, TypeName: "Item", Definitions: map[string]smd.Definition{"Item": def},
		}},
		"a.Find": {
			Parameters: []smd.JSONSchema{
				{Name: "filter", Type: smd.Object, TypeName: "Filter", Definitions: map[string]smd.Definition{"Filter": def, "Shared": def}},
				{Name: "inline", Type: smd.Object, Properties: props},
			},
			Returns: smd.JSONSchema{Type: smd.Object, TypeName: "Shared", Definitions: map[string]smd.Definition{"Shared": def}},
		},
	}}, Settings{})

	type field struct {
		name     string
		required bool
		typ      string
	}

	reply := []field{
		{name: "id", required: true, typ: `"integer"`},
		{name: "tags", required: false, typ: `"array"`},
		{name: "readAt", required: true, typ: `["string","null"]`},
		{name: "note", required: false, typ: `"string"`},
		{name: "legacy", required: false, typ: `["string","null"]`},
	}
	request := []field{
		{name: "id", required: true, typ: `"integer"`},
		{name: "tags", required: false, typ: `"array"`},
		{name: "readAt", required: false, typ: `["string","null"]`},
		{name: "note", required: false, typ: `["string","null"]`},
		{name: "legacy", required: false, typ: `["string","null"]`},
	}

	params := property(t, message(t, doc, "a_Find").Payload, "params")

	for name, tc := range map[string]struct {
		schema *Schema
		fields []field
	}{
		"reply":   {component(t, doc, "Item"), reply},
		"request": {component(t, doc, "Filter"), request},
		"shared":  {component(t, doc, "Shared"), request},
		"inline":  {property(t, params, "inline"), request},
	} {
		for _, f := range tc.fields {
			t.Run(name+"/"+f.name, func(t *testing.T) {
				if got := typeJSON(t, property(t, tc.schema, f.name)); got != f.typ {
					t.Fatalf("got type %s, want %s", got, f.typ)
				}

				if got := slices.Contains(tc.schema.Required, f.name); got != f.required {
					t.Fatalf("got required %v, want %v", got, f.required)
				}
			})
		}
	}
}

// TestEnumAndFormat checks that enum and format reach both properties and parameters, and that a
// nullable enum lets null through.
func TestEnumAndFormat(t *testing.T) {
	// spare capacity lets an append without a copy overwrite the enum of SMD
	backing := []any{"draft", "published", "spare"}
	statuses := backing[:2]
	item := smd.Definition{Type: smd.Object, Properties: smd.PropertyList{
		{Name: "status", Type: smd.String, Enum: statuses},
		{Name: "prevStatus", Type: smd.String, Optional: true, Nullable: true, Enum: statuses},
		{Name: "createdAt", Type: smd.String, Format: "date-time"},
		{Name: "readAt", Type: smd.String, Optional: true, Nullable: true, Format: "date-time"},
	}}

	doc := newTestSchema(t, smd.Schema{Services: map[string]smd.Service{
		"a.Get": {
			Parameters: []smd.JSONSchema{
				{Name: "status", Type: smd.String, Enum: statuses},
				{Name: "since", Type: smd.String, Optional: true, Format: "date-time"},
			},
			Returns: smd.JSONSchema{Type: smd.Object, TypeName: "Item", Definitions: map[string]smd.Definition{"Item": item}},
		},
	}}, Settings{})

	sch := component(t, doc, "Item")

	if got := property(t, sch, "status").Enum; !reflect.DeepEqual(got, statuses) {
		t.Fatalf("got status enum %v, want %v", got, statuses)
	}

	prev := property(t, sch, "prevStatus")
	if got, want := prev.Enum, []any{"draft", "published", nil}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got nullable enum %v, want %v", got, want)
	}

	if got := typeJSON(t, prev); got != `["string","null"]` {
		t.Fatalf("got nullable enum type %s, want [string, null]", got)
	}

	if backing[2] != "spare" {
		t.Fatalf("nullable changed the enum of SMD")
	}

	for _, name := range []string{"createdAt", "readAt"} {
		if got := property(t, sch, name).Format; got != "date-time" {
			t.Fatalf("got %s format %q, want date-time", name, got)
		}
	}

	params := property(t, message(t, doc, "a_Get").Payload, "params")
	if got := property(t, params, "status").Enum; !reflect.DeepEqual(got, statuses) {
		t.Fatalf("got parameter enum %v, want %v", got, statuses)
	}

	if got := property(t, params, "since").Format; got != "date-time" {
		t.Fatalf("got parameter format %q, want date-time", got)
	}
}
