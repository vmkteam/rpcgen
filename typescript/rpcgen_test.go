package typescript

import (
	"bytes"
	"flag"
	"os"
	"strings"
	"testing"

	"github.com/vmkteam/zenrpc/v2"
	"github.com/vmkteam/zenrpc/v2/smd"
	"github.com/vmkteam/zenrpc/v2/testdata"
)

const (
	clientTS = "./testdata/catalogue_client.ts"
	classes  = "./testdata/catalogue_with_classes.ts"
	typeOnly = "./testdata/catalogue_with_types_only.ts"
)

var update = flag.Bool("update", false, "update .ts files")

func TestGenerateTypeScriptClient(t *testing.T) {
	rpc := zenrpc.NewServer(zenrpc.Options{})
	rpc.Register("catalogue", testdata.CatalogueService{})

	cl := NewClient(rpc.SMD(), Settings{})

	generated, err := cl.Generate()
	if err != nil {
		t.Fatalf("generate typescript client: %v", err)
	}

	if *update {
		var f *os.File
		f, err = os.Create(clientTS)
		if err != nil {
			t.Fatal(err)
		}
		_, err = f.Write(generated)
		if err != nil {
			t.Fatal(err)
		}
		return
	}

	testData, err := os.ReadFile(clientTS)
	if err != nil {
		t.Fatalf("open test data file: %v", err)
	}

	// cut first line with version from comparsion
	_, generatedBody, _ := bytes.Cut(generated, []byte{'\n'})
	_, testDataBody, _ := bytes.Cut(testData, []byte{'\n'})

	if !bytes.Equal(generatedBody, testDataBody) {
		t.Fatalf("bad generator output")
	}
}

func TestGenerateTypeScriptClasses(t *testing.T) {
	rpc := zenrpc.NewServer(zenrpc.Options{})
	rpc.Register("catalogue", testdata.CatalogueService{})

	cl := NewClient(rpc.SMD(), Settings{WithClasses: true})

	generated, err := cl.Generate()
	if err != nil {
		t.Fatalf("generate typescript client: %v", err)
	}

	if *update {
		var f *os.File
		f, err = os.Create(classes)
		if err != nil {
			t.Fatal(err)
		}
		_, err = f.Write(generated)
		if err != nil {
			t.Fatal(err)
		}
		return
	}

	testData, err := os.ReadFile(classes)
	if err != nil {
		t.Fatalf("open test data file: %v", err)
	}

	// cut first line with version from comparsion
	_, generatedBody, _ := bytes.Cut(generated, []byte{'\n'})
	_, testDataBody, _ := bytes.Cut(testData, []byte{'\n'})

	if !bytes.Equal(generatedBody, testDataBody) {
		t.Fatalf("bad generator output")
	}
}

func TestGenerateTypeScriptTypesOnly(t *testing.T) {
	rpc := zenrpc.NewServer(zenrpc.Options{})
	rpc.Register("catalogue", testdata.CatalogueService{})

	cl := NewClient(rpc.SMD(), Settings{TypesOnly: true})

	generated, err := cl.Generate()
	if err != nil {
		t.Fatalf("generate typescript client: %v", err)
	}

	if *update {
		var f *os.File
		f, err = os.Create(typeOnly)
		if err != nil {
			t.Fatal(err)
		}
		_, err = f.Write(generated)
		if err != nil {
			t.Fatal(err)
		}
		return
	}

	testData, err := os.ReadFile(typeOnly)
	if err != nil {
		t.Fatalf("open test data file: %v", err)
	}

	// cut first line with version from comparsion
	_, generatedBody, _ := bytes.Cut(generated, []byte{'\n'})
	_, testDataBody, _ := bytes.Cut(testData, []byte{'\n'})

	if !bytes.Equal(generatedBody, testDataBody) {
		t.Fatalf("bad generator output")
	}
}

func TestGenerateTypeScriptIdempotencyKey(t *testing.T) {
	id := []smd.JSONSchema{{Name: "id", Type: smd.Integer}}
	schema := smd.Schema{Services: map[string]smd.Service{
		"order.List":   {Returns: smd.JSONSchema{Type: smd.Boolean}},
		"order.Get":    {Parameters: id, Returns: smd.JSONSchema{Type: smd.Boolean}},
		"order.Cancel": {Returns: smd.JSONSchema{Type: smd.Boolean}, IdempotencyKey: true},
		"order.Create": {Parameters: id, Returns: smd.JSONSchema{Type: smd.Boolean}, IdempotencyKey: true},
	}}

	tests := []struct {
		name      string
		signature string
		send      string
	}{
		{"without params and key", "list(): Promise<boolean>", "send('order.List')"},
		{"with params, without key", "get(params: IOrderGetParams): Promise<boolean>", "send('order.Get', params)"},
		{"without params, with key", "cancel(options?: { idempotencyKey?: string }): Promise<boolean>", "send('order.Cancel', undefined, options)"},
		{"with params and key", "create(params: IOrderCreateParams, options?: { idempotencyKey?: string }): Promise<boolean>", "send('order.Create', params, options)"},
	}

	client, err := NewClient(schema, Settings{}).Generate()
	if err != nil {
		t.Fatalf("generate typescript client: %v", err)
	}

	typesOnly, err := NewClient(schema, Settings{TypesOnly: true}).Generate()
	if err != nil {
		t.Fatalf("generate typescript types: %v", err)
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if want := "    " + tt.signature + " {\n      return " + tt.send + "\n    }"; !strings.Contains(string(client), want) {
				t.Errorf("client has no method:\n%s\ngot:\n%s", want, client)
			}
			if want := "    " + tt.signature; !strings.Contains(string(typesOnly), want) {
				t.Errorf("RpcMethods has no method:\n%s\ngot:\n%s", want, typesOnly)
			}
		})
	}
}
