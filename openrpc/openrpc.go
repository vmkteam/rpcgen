package openrpc

import (
	"encoding/json"

	openrpc "github.com/vmkteam/meta-schema/v2"
	"github.com/vmkteam/zenrpc/v2/smd"
)

// Generator main package structure
type Generator struct {
	schema document
}

// NewClient create Generator from zenrpc/v2 SMD.
func NewClient(schema smd.Schema, title, host string) *Generator {
	if title == "" {
		title = "json-rpc 2.0 sever"
	}
	if host == "" {
		host = "http://localhost"
	}

	return &Generator{schema: newDocument(NewSchema(schema, title, host), schema)}
}

// Generate returns generated openrpc schema.
func (g Generator) Generate() ([]byte, error) {
	return json.MarshalIndent(g.schema, "", "	")
}

// document is openrpc.OpenrpcDocument with extensions of methods: meta-schema has no field for them.
// Fields keep the order of openrpc.OpenrpcDocument.
type document struct {
	Openrpc      *openrpc.Openrpc                     `json:"openrpc"`
	Info         *openrpc.InfoObject                  `json:"info"`
	ExternalDocs *openrpc.ExternalDocumentationObject `json:"externalDocs,omitempty"`
	Servers      []openrpc.ServerObject               `json:"servers,omitempty"`
	Methods      []method                             `json:"methods"`
	Components   *openrpc.Components                  `json:"components,omitempty"`
}

// method is a method object with the x-idempotency-key extension.
type method struct {
	object         openrpc.MethodOrReference
	idempotencyKey bool
}

// idempotencyKeyDescriptor describes idempotencyKey of the request object in the x-idempotency-key extension of a method.
var idempotencyKeyDescriptor = openrpc.ContentDescriptorObject{
	Name:        "idempotencyKey",
	Description: "idempotency key: a retry with the same key does not repeat the action",
	Schema: &openrpc.JSONSchema{JSONSchemaObject: &openrpc.JSONSchemaObject{
		Type:   &openrpc.Type{SimpleType: openrpc.SimpleType(smd.String)},
		Format: "uuid",
	}},
}

// newDocument wraps doc and marks its methods which take idempotency key into account according to schema.
func newDocument(doc openrpc.OpenrpcDocument, schema smd.Schema) document {
	var methods []method
	for _, m := range doc.Methods {
		methods = append(methods, method{
			object:         m,
			idempotencyKey: m.MethodObject != nil && schema.Services[m.MethodObject.Name].IdempotencyKey,
		})
	}

	return document{
		Openrpc:      doc.Openrpc,
		Info:         doc.Info,
		ExternalDocs: doc.ExternalDocs,
		Servers:      doc.Servers,
		Methods:      methods,
		Components:   doc.Components,
	}
}

// MarshalJSON appends the x-idempotency-key extension to the method object.
func (m method) MarshalJSON() ([]byte, error) {
	b, err := json.Marshal(m.object)
	if err != nil || !m.idempotencyKey {
		return b, err
	}

	ext, err := json.Marshal(idempotencyKeyDescriptor)
	if err != nil {
		return nil, err
	}

	b = append(b[:len(b)-1], `,"x-idempotency-key":`...)
	b = append(b, ext...)

	return append(b, '}'), nil
}
