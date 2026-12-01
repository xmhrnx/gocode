package direct

import (
	"context"
	"io"
	"testing"
	"time"
)

func TestTwoEndpointsConnectDirectly(t *testing.T) {
	IncludeLoopback = true
	defer func() { IncludeLoopback = false }()
	stunServers = nil // no network in tests: local candidates only
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	desk, err := Open()
	if err != nil {
		t.Fatal(err)
	}
	defer desk.Close()
	phone, err := Open()
	if err != nil {
		t.Fatal(err)
	}
	defer phone.Close()
	ln, err := desk.Listen()
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	deskCands, phoneCands := desk.Candidates(ctx), phone.Candidates(ctx)
	desk.Punch(phoneCands)
	phone.Punch(deskCands)
	accepted := make(chan io.ReadWriteCloser, 1)
	go func() {
		s, err := ln.Accept(ctx)
		if err != nil {
			t.Error(err)
			return
		}
		accepted <- s
	}()
	stream, err := phone.Dial(ctx, deskCands)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	if _, err := stream.Write([]byte("hello")); err != nil {
		t.Fatal(err)
	}
	other := <-accepted
	defer other.Close()
	buf := make([]byte, 5)
	if _, err := io.ReadFull(other, buf); err != nil || string(buf) != "hello" {
		t.Fatalf("read %q %v", buf, err)
	}
}
