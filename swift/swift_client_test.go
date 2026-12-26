package swift

import (
	"bytes"
	"flag"
	"os"
	"testing"

	"github.com/vmkteam/rpcgen/v2/swift/testdata"
	"github.com/vmkteam/zenrpc/v2"
	"github.com/vmkteam/zenrpc/v2/smd"
)

const rpcGenFilePath = "./testdata/rpc.generated.swift"
const rpcPublicGenFilePath = "./testdata/rpc.public.generated.swift"
const protocolGenFilePath = "./testdata/protocol.generated.swift"

var update = flag.Bool("update", false, "update .swift files")

func TestGenerator_Generate(t *testing.T) {
	type fields struct {
		settings    Settings
		servicesMap map[string]zenrpc.Invoker
	}
	tests := []struct {
		name       string
		fields     fields
		outputFile string
		wantErr    bool
	}{
		{
			name: "generate rpc",
			fields: fields{
				servicesMap: map[string]zenrpc.Invoker{
					"arith": testdata.ArithService{},
				},
				settings: Settings{},
			},
			outputFile: rpcGenFilePath,
		},
		{
			name: "generate public rpc",
			fields: fields{
				servicesMap: map[string]zenrpc.Invoker{
					"arith": testdata.ArithService{},
				},
				settings: Settings{IsPublic: true},
			},
			outputFile: rpcPublicGenFilePath,
		},
		{
			name: "generate multi protocol",
			fields: fields{
				servicesMap: map[string]zenrpc.Invoker{
					"arith": testdata.ArithService{},
				},
				settings: Settings{IsProtocol: true},
			},
			outputFile: protocolGenFilePath,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rpc := zenrpc.NewServer(zenrpc.Options{})
			for sn, service := range tt.fields.servicesMap {
				rpc.Register(sn, service)
			}

			cl := NewClient(rpc.SMD(), tt.fields.settings)
			got, err := cl.Generate()
			if err != nil {
				t.Fatalf("generate swift client: %v", err)
			}

			if *update {
				var f *os.File
				f, err = os.Create(tt.outputFile)
				if err != nil {
					t.Fatal(err)
				}
				_, err = f.Write(got)
				if err != nil {
					t.Fatal(err)
				}
				return
			}

			testData, err := os.ReadFile(tt.outputFile)
			if err != nil {
				t.Fatalf("open test data file: %v", err)
			}

			_, generatedBody, _ := bytes.Cut(got, []byte{'\n'})
			_, testDataBody, _ := bytes.Cut(testData, []byte{'\n'})

			if !bytes.Equal(generatedBody, testDataBody) {
				t.Fatalf("bad generator output")
			}
		})
	}
}

func TestGenerator_MultilineDescriptions(t *testing.T) {
	schema := smd.Schema{Services: map[string]smd.Service{
		"products.Get": {
			Parameters: []smd.JSONSchema{{
				Name:        "search",
				Type:        smd.Object,
				TypeName:    "ProductSearch",
				Description: "Search filters.\r\n\r\nUse the same filters when loading more results.\rClear them for a new search.",
				Properties: smd.PropertyList{{
					Name:        "searchId",
					Type:        smd.String,
					Optional:    true,
					Description: "Pass the search ID when loading\nnext pages of the same search.",
				}},
			}},
		},
	}}

	tests := []struct {
		name     string
		settings Settings
		want     string
	}{
		{
			name: "model field",
			want: `    /// Pass the search ID when loading
    /// next pages of the same search.
    var searchId: String?`,
		},
		{
			name:     "protocol parameter",
			settings: Settings{IsProtocol: true},
			want: `	///  - search : Search filters.
	///
	///    Use the same filters when loading more results.
	///    Clear them for a new search.
	/// - Returns:`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewClient(schema, tt.settings).Generate()
			if err != nil {
				t.Fatalf("generate swift client: %v", err)
			}
			if !bytes.Contains(got, []byte(tt.want)) {
				t.Errorf("missing comment:\n%s\nin generated Swift:\n%s", tt.want, got)
			}
		})
	}
}
