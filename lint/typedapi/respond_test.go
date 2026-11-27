package typedapi_test

import (
	"context"
	"encoding/json"
	"net"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func TestRespondCancelsTheRunWhenTheAskerGoes(t *testing.T) {
	old := typedapi.HeartbeatInterval
	typedapi.HeartbeatInterval = 20 * time.Millisecond
	t.Cleanup(func() { typedapi.HeartbeatInterval = old })

	client, server := net.Pipe()
	cancelled := make(chan struct{})
	go func() {
		_, _ = typedapi.RespondContext(context.Background(), server, server, func(ctx context.Context, _ typedapi.Request) (typedapi.Outcome, error) {
			<-ctx.Done()
			close(cancelled)
			return typedapi.Outcome{}, ctx.Err()
		})
	}()
	if err := json.NewEncoder(client).Encode(typedapi.Request{}); err != nil {
		t.Fatal(err)
	}
	_ = client.Close()
	select {
	case <-cancelled:
	case <-time.After(5 * time.Second):
		t.Fatal("the run kept going after the asker went away")
	}
}
