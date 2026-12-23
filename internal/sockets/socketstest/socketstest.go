package socketstest

import (
	"testing"
	"time"

	"github.com/ItakawaM/gophpipe/internal/sockets"
	"go.nanomsg.org/mangos/v3"
	"go.nanomsg.org/mangos/v3/protocol"

	// registers inproc transport
	_ "go.nanomsg.org/mangos/v3/transport/inproc"
)

// NewPair creates a sender and receiver of the provided protocol.
// It uses inproc as transport and can be safely used in parallel tests.
//
// It closes the sockets in a Cleanup.
func NewPair(t *testing.T, newSender, newReceiver sockets.SocketFunc) (sender, receiver protocol.Socket) {
	t.Helper()

	addr := "inproc://" + t.Name()

	receiver, err := sockets.New(newReceiver, sockets.Option{
		Key:   mangos.OptionRecvDeadline,
		Value: time.Second,
	})
	if err != nil {
		t.Fatalf("New(receiver) = %v", err)
	}
	t.Cleanup(func() {
		sockets.Close(receiver)
	})

	if err := receiver.Listen(addr); err != nil {
		t.Fatalf("Listen(%q) = %v", addr, err)
	}

	sender, err = sockets.New(newSender)
	if err != nil {
		t.Fatalf("New(sender) = %v", err)
	}
	t.Cleanup(func() {
		sockets.Close(sender)
	})

	if err := sender.Dial(addr); err != nil {
		t.Fatalf("Dial(%q) = %v", addr, err)
	}

	return sender, receiver
}
