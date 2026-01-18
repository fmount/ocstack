module github.com/fmount/ocstack

go 1.24.0

toolchain go1.24.2

require (
	github.com/fmount/ocstack/mcp v0.0.0-00010101000000-000000000000
	github.com/ollama/ollama v0.6.8
	golang.org/x/term v0.30.0
	google.golang.org/genai v1.40.0
)

require (
	cloud.google.com/go v0.116.0 // indirect
	cloud.google.com/go/auth v0.9.3 // indirect
	cloud.google.com/go/compute/metadata v0.5.0 // indirect
	github.com/golang/groupcache v0.0.0-20210331224755-41bb18bfe9da // indirect
	github.com/google/go-cmp v0.6.0 // indirect
	github.com/google/s2a-go v0.1.8 // indirect
	github.com/googleapis/enterprise-certificate-proxy v0.3.4 // indirect
	github.com/gorilla/websocket v1.5.3 // indirect
	go.opencensus.io v0.24.0 // indirect
	golang.org/x/crypto v0.36.0 // indirect
	golang.org/x/net v0.38.0 // indirect
	golang.org/x/sys v0.31.0 // indirect
	golang.org/x/text v0.23.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20240903143218-8af14fe29dc1 // indirect
	google.golang.org/grpc v1.66.2 // indirect
	google.golang.org/protobuf v1.34.2 // indirect
)

// Replace llm module as we work with a single repo
replace github.com/fmount/ocstack/gollm => ./gollm

// Replace templates module as we work with a single repo
replace github.com/fmount/ocstack/template => ./template

// Replace tools module as we work with a single repo
replace github.com/fmount/ocstack/tools => ./tools

// Replace mcp module as we work with a single repo
replace github.com/fmount/ocstack/mcp => ./mcp
