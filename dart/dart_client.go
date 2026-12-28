package dart

import (
	"bytes"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"text/template"

	"github.com/vmkteam/rpcgen/v2/gen"
	"github.com/vmkteam/zenrpc/v2/smd"
)

const (
	defaultPart = "generated_rpc_client"
	version     = "1.1.1"

	Bool   = "bool"
	Int    = "int"
	Double = "double"
	String = "String"
	Void   = "void"
	// Map is a type of objects without a class: Go maps, any and structs without fields.
	Map = "Map<String, dynamic>"
)

var (
	linebreakRegex = regexp.MustCompile("[\r\n]+")
	zeroValues     = map[string]string{Int: "0", Double: "0.0", String: "''", Bool: "false"}

	// busyNames can't be field names: Dart reserved words and members of the generated models (Object, Equatable, toJson).
	busyNames = map[string]struct{}{
		"assert": {}, "break": {}, "case": {}, "catch": {}, "class": {}, "const": {}, "continue": {}, "default": {},
		"do": {}, "else": {}, "enum": {}, "extends": {}, "false": {}, "final": {}, "finally": {}, "for": {}, "if": {},
		"in": {}, "is": {}, "new": {}, "null": {}, "rethrow": {}, "return": {}, "super": {}, "switch": {}, "this": {},
		"throw": {}, "true": {}, "try": {}, "var": {}, "void": {}, "while": {}, "with": {},

		"hashCode": {}, "noSuchMethod": {}, "props": {}, "runtimeType": {}, "stringify": {}, "toJson": {}, "toString": {},
	}
)

type Namespaces []Namespace

type Namespace struct {
	Name    string
	Methods []Method
}

type Method struct {
	Name        string
	SafeName    string
	Description []string
	Parameters  []Parameter
	Returns     Parameter
	// all params and return models, used in method
	Models []Parameter
	// typed errors of the method, sorted by code
	Errors []Error
}

func (m Method) ParamsClass() string {
	return m.SafeName + "Params"
}

func (m Method) ErrorsClass() string {
	return m.SafeName + "Errors"
}

// Error is a typed error of the method from smd.Service.Errors.
type Error struct {
	Code    int
	Message string
}

// ConstName returns Dart constant name for the error code: code404, codeMinus32603.
func (e Error) ConstName() string {
	return "code" + strings.Replace(strconv.Itoa(e.Code), "-", "Minus", 1)
}

type Parameter struct {
	Name         string
	Description  []string
	Type         string
	BaseType     string
	ReturnType   string
	Optional     bool
	DefaultValue string
	IsArray      bool
	IsObject     bool
	Properties   []Parameter
}

// FieldName returns Dart field name: new -> new_, props -> props_. The JSON key stays the same.
func (p Parameter) FieldName() string {
	if _, ok := busyNames[p.Name]; ok {
		return p.Name + "_"
	}
	return p.Name
}

// ZeroValue returns Dart literal of Go zero value for required scalar, list and map fields.
// Go server omits zero values of omitempty fields and sends nil slices and maps as null,
// so fromJson must fall back to the zero value as json.Unmarshal does.
// Returns empty string for optional fields and objects.
func (p Parameter) ZeroValue() string {
	switch {
	case p.Optional:
		return ""
	case strings.HasPrefix(p.Type, "List<"):
		return "[]"
	case strings.HasPrefix(p.Type, "Map<"):
		return "{}"
	}

	return zeroValues[p.Type]
}

func (ns Namespaces) Models() []Parameter {
	var out []Parameter
	m := make(map[string]Parameter)
	for _, namespace := range ns {
		for _, method := range namespace.Methods {
			for _, p := range method.Models {
				m[p.Type] = p
			}
		}
	}
	for _, p := range m {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Type < out[j].Type
	})
	return out
}

type TypeMapper func(in smd.JSONSchema, dartType Parameter) Parameter

type templateData struct {
	gen.GeneratorData
	Part       string
	Namespaces Namespaces
	Models     []Parameter
}

type Generator struct {
	schema smd.Schema
	// names of objects without properties, see emptyObjects
	emptyObjects map[string]bool

	settings Settings
}

type Settings struct {
	Part       string
	TypeMapper TypeMapper
}

func NewClient(schema smd.Schema, settings Settings) *Generator {
	return &Generator{schema: schema, emptyObjects: emptyObjects(schema), settings: settings}
}

// Generate returns generated Dart client
func (g *Generator) Generate() ([]byte, error) {
	data := templateData{Part: defaultPart, GeneratorData: gen.DefaultGeneratorData().AddLangAndLocalVersion(version, "dart")}

	if g.settings.Part != "" {
		data.Part = g.settings.Part
	}

	for _, namespaceName := range gen.GetNamespaceNames(g.schema) {
		data.Namespaces = append(data.Namespaces, Namespace{
			Name:    namespaceName,
			Methods: g.getNamespaceMethods(g.schema, namespaceName),
		})
	}
	data.Models = data.Namespaces.Models()

	tmpl, err := template.New("dart_client").Funcs(gen.TemplateFuncs).Parse(client)
	if err != nil {
		return nil, err
	}

	// compile template
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil

}

// getNamespaceMethods return all namespace methods
func (g *Generator) getNamespaceMethods(schema smd.Schema, namespace string) (res []Method) {
	for name, service := range schema.Services {
		if gen.GetNamespace(name) == namespace {
			res = append(res, g.newMethod(name, service))
		}
	}

	sort.Slice(res, func(i, j int) bool {
		return res[i].Name < res[j].Name
	})

	return res
}

func (g *Generator) newMethod(methodName string, service smd.Service) Method {
	desc := linebreakRegex.ReplaceAllString(service.Description, "\n")

	method := Method{
		Name:        gen.GetMethodName(methodName),
		SafeName:    strings.ReplaceAll(gen.GetMethodName(methodName), ".", ""),
		Description: strings.Split(desc, "\n"),
		Returns:     g.prepareParameter(service.Returns),
	}
	method.Parameters = g.prepareParameters(service.Parameters)
	method.Models = g.prepareModels(service)

	// smd_generators can't decode maps as a method result
	if strings.Contains(method.Returns.Type, Map) {
		method.Returns.Type = Void
		method.Returns.Optional = false
	}

	for _, code := range slices.Sorted(maps.Keys(service.Errors)) {
		method.Errors = append(method.Errors, Error{
			Code:    code,
			Message: linebreakRegex.ReplaceAllString(service.Errors[code], " "),
		})
	}

	return method
}

func (g *Generator) prepareModels(service smd.Service) []Parameter {
	var out []Parameter

	params := g.definitionsToParams(service)
	params = append(params, g.prepareParameter(service.Returns))
	params = append(params, g.prepareParameters(service.Parameters)...)
	// remove non-objects and empty objects
	for i, p := range params {
		if !params[i].IsObject || len(params[i].Properties) == 0 {
			continue
		}
		out = append(out, p)
	}

	return out
}

func (g *Generator) definitionsToParams(service smd.Service) []Parameter {
	var out []Parameter
	for _, typeName := range slices.Sorted(maps.Keys(service.Returns.Definitions)) {
		out = append(out, g.definitionToParam(typeName, service.Returns.Definitions[typeName]))
	}
	for _, p := range service.Parameters {
		for _, typeName := range slices.Sorted(maps.Keys(p.Definitions)) {
			out = append(out, g.definitionToParam(typeName, p.Definitions[typeName]))
		}
	}
	return out
}

func (g *Generator) definitionToParam(typeName string, definition smd.Definition) Parameter {
	name := modelName(typeName)
	return Parameter{
		Name:       name,
		Type:       name,
		IsObject:   definition.Type == smd.Object,
		Properties: g.propertiesToParams(definition.Properties),
	}
}

// propertiesToParams convert smd.PropertyList to []Parameter
func (g *Generator) propertiesToParams(list smd.PropertyList) []Parameter {
	var parameters []Parameter
	for _, prop := range list {
		p := Parameter{
			Name:        prop.Name,
			Optional:    prop.Optional,
			Description: gen.StringToSlice(prop.Description, "\n"),
		}

		pType := dartType(prop.Type)
		if prop.Type == smd.Object && prop.Ref != "" {
			pType = strings.TrimPrefix(prop.Ref, gen.DefinitionsPrefix)
			p.IsObject = true
		}

		if prop.Type == smd.Array {
			pType = arrayType(prop.Items)
			p.IsArray = true
		}

		p.Type = pType

		if g.settings.TypeMapper != nil {
			p = g.settings.TypeMapper(smd.JSONSchema{
				Name:        prop.Name,
				Type:        prop.Type,
				TypeName:    pType,
				Description: prop.Description,
				Optional:    prop.Optional,
				Items:       prop.Items,
				Definitions: prop.Definitions,
			}, p)
		}
		p.Type = g.resolveType(p.Type)
		parameters = append(parameters, p)
	}

	sort.Slice(parameters, func(i, j int) bool {
		return parameters[i].Name < parameters[j].Name
	})

	return parameters
}

func (g *Generator) prepareParameters(in []smd.JSONSchema) []Parameter {
	var out []Parameter
	for _, param := range in {
		out = append(out, g.prepareParameter(param))
	}

	return out
}

// prepareParameter create Parameter from smd.JSONSchema
func (g *Generator) prepareParameter(in smd.JSONSchema) Parameter {
	out := Parameter{
		Name:        in.Name,
		Description: gen.StringToSlice(in.Description, "\n"),
		BaseType:    dartType(in.Type),
		Optional:    in.Optional,
		Properties:  g.propertiesToParams(in.Properties),
	}

	pType := dartType(in.Type)
	if in.Type == smd.Object {
		if typeName := objectTypeName(in); typeName != "" {
			pType = typeName
		}
		out.IsObject = true
	}

	if in.Type == smd.Array {
		pType = arrayType(in.Items)
		out.IsArray = true
	}
	out.Type = pType
	out.ReturnType = pType

	defaultValue := ""
	if in.Default != nil {
		defaultValue = string(*in.Default)
	}
	out.DefaultValue = defaultValue

	if g.settings.TypeMapper != nil {
		out = g.settings.TypeMapper(in, out)
	}
	out.Type = g.resolveType(out.Type)

	return out
}

// objectTypeName returns type name of the object, empty for Go maps and any.
func objectTypeName(in smd.JSONSchema) string {
	if in.TypeName == "" && smd.IsSMDTypeName(in.Description, in.Type) {
		return in.Description
	}
	return in.TypeName
}

// emptyObjects returns names of objects without properties: the client has no classes for them.
func emptyObjects(schema smd.Schema) map[string]bool {
	empty := make(map[string]bool)
	add := func(name string, properties smd.PropertyList) {
		if isEmpty, ok := empty[name]; !ok || isEmpty {
			empty[name] = len(properties) == 0
		}
	}

	for _, service := range schema.Services {
		for _, in := range append([]smd.JSONSchema{service.Returns}, service.Parameters...) {
			if name := objectTypeName(in); in.Type == smd.Object && name != "" {
				add(name, in.Properties)
			}
			for name, definition := range in.Definitions {
				add(name, definition.Properties)
			}
		}
	}

	return empty
}

// resolveType converts SMD type names to valid Dart types. It is called after TypeMapper,
// so the mapper gets the names as they are in the schema.
func (g *Generator) resolveType(typeName string) string {
	if item, ok := strings.CutPrefix(typeName, "List<"); ok {
		return fmt.Sprintf("List<%s>", g.resolveType(strings.TrimSuffix(item, ">")))
	}
	if typeName == Void || g.emptyObjects[typeName] {
		return Map
	}
	return modelName(typeName)
}

// modelName converts type name from other Go package the way zenrpc names results: model.Point -> ModelPoint.
func modelName(typeName string) string {
	if !strings.Contains(typeName, ".") {
		return typeName
	}
	return smd.TypeName(typeName, smd.Object)
}

// dartType convert smd types to dart types
func dartType(smdType string) string {
	switch smdType {
	case smd.String:
		return String
	case smd.Boolean:
		return Bool
	case smd.Float:
		return Double
	case smd.Integer:
		return Int
	}
	return Void
}

func arrayType(items map[string]string) string {
	var subType string
	if scalar, ok := items["type"]; ok {
		subType = dartType(scalar)
	}
	if ref, ok := items["$ref"]; ok {
		subType = strings.TrimPrefix(ref, gen.DefinitionsPrefix)
	}
	return fmt.Sprintf("List<%s>", subType)
}
