package hashlane_test

import (
	"bytes"
	"context"
	"testing"
)

func TestBug01_PayloadIsolate(t *testing.T) {
	e := newEngine(t)
	payload := []byte("sample")
	if err := e.Put(context.Background(), "a", payload, map[string]string{"k": "v"}); err != nil {
		t.Fatal(err)
	}
	payload[0] = 'X'
	r, err := e.Get("a")
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(r.Payload, payload) {
		t.Fatalf("payload alias: got %q want not mutated", r.Payload)
	}
}
