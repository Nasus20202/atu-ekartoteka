package telemetry

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/url"

	collogspb "go.opentelemetry.io/proto/otlp/collector/logs/v1"
	coltracepb "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/proto"
)

// sender delivers one cleaned browser export to the collector on the protocol
// the server exports with.
type sender interface {
	send(ctx context.Context, signal string, message proto.Message) error
	close() error
}

func newSender(endpoint string, useGRPC bool) (sender, error) {
	if useGRPC {
		return newGRPCSender(endpoint)
	}
	return httpSender{endpoint: endpoint}, nil
}

type httpSender struct {
	endpoint string
}

func (s httpSender) send(ctx context.Context, signal string, message proto.Message) error {
	payload, err := proto.Marshal(message)
	if err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, signalURL(s.endpoint, signal), bytes.NewReader(payload))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", protobufContentType)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return err
	}
	_ = response.Body.Close()
	if response.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("collector refused with status %d", response.StatusCode)
	}
	return nil
}

func (httpSender) close() error { return nil }

type grpcSender struct {
	conn   *grpc.ClientConn
	traces coltracepb.TraceServiceClient
	logs   collogspb.LogsServiceClient
}

// newGRPCSender connects to the collector's gRPC port. The connection is made
// on the first export, and the endpoint's scheme picks TLS or plaintext.
func newGRPCSender(endpoint string) (grpcSender, error) {
	parsed, err := url.Parse(endpoint)
	if err != nil {
		return grpcSender{}, err
	}
	transport := grpc.WithTransportCredentials(insecure.NewCredentials())
	if parsed.Scheme == "https" {
		transport = grpc.WithTransportCredentials(credentials.NewTLS(nil))
	}
	conn, err := grpc.NewClient(parsed.Host, transport)
	if err != nil {
		return grpcSender{}, err
	}
	return grpcSender{
		conn:   conn,
		traces: coltracepb.NewTraceServiceClient(conn),
		logs:   collogspb.NewLogsServiceClient(conn),
	}, nil
}

func (s grpcSender) send(ctx context.Context, _ string, message proto.Message) error {
	switch request := message.(type) {
	case *coltracepb.ExportTraceServiceRequest:
		_, err := s.traces.Export(ctx, request)
		return err
	case *collogspb.ExportLogsServiceRequest:
		_, err := s.logs.Export(ctx, request)
		return err
	}
	return fmt.Errorf("no OTLP/gRPC service for %T", message)
}

func (s grpcSender) close() error { return s.conn.Close() }
