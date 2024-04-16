// Package codec registers a JSON codec so gRPC can encode/decode plain Go
// structs without requiring protobuf-generated types.
package codec

import (
	"encoding/json"

	"google.golang.org/grpc/encoding"
)

func init() {
	encoding.RegisterCodec(JSON{})
}

// JSON is a gRPC codec that marshals messages as JSON.
// Registering under the name "proto" overrides the default protobuf codec,
// allowing plain Go structs to be used as gRPC request/response types.
type JSON struct{}

func (JSON) Marshal(v any) ([]byte, error)        { return json.Marshal(v) }
func (JSON) Unmarshal(data []byte, v any) error   { return json.Unmarshal(data, v) }
func (JSON) Name() string                         { return "proto" }
