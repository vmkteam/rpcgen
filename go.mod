module github.com/vmkteam/rpcgen/v2

go 1.24.0

require (
	github.com/vmkteam/meta-schema/v2 v2.0.1
	github.com/vmkteam/zenrpc v1.1.1
	github.com/vmkteam/zenrpc/v2 v2.3.1
	golang.org/x/text v0.34.0
)

require (
	github.com/beorn7/perks v1.0.1 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/gorilla/websocket v1.5.3 // indirect
	github.com/iancoleman/orderedmap v0.2.0 // indirect
	github.com/munnerz/goautoneg v0.0.0-20191010083416-a7dc8b61c822 // indirect
	github.com/prometheus/client_golang v1.23.2 // indirect
	github.com/prometheus/client_model v0.6.2 // indirect
	github.com/prometheus/common v0.67.5 // indirect
	github.com/prometheus/procfs v0.19.2 // indirect
	go.yaml.in/yaml/v2 v2.4.3 // indirect
	golang.org/x/sys v0.41.0 // indirect
	google.golang.org/protobuf v1.36.11 // indirect
)

replace github.com/vmkteam/zenrpc/v2 => ../zenrpc-TOOL-323
