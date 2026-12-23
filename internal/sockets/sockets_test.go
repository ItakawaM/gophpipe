package sockets_test

import (
	"testing"
	"testing/synctest"
	"time"

	pb "github.com/ItakawaM/gophpipe/gen/go/testutil/v1"
	"github.com/ItakawaM/gophpipe/internal/sockets"
	"github.com/ItakawaM/gophpipe/internal/sockets/socketstest"
	"github.com/ItakawaM/gophpipe/internal/testutil"
	"go.nanomsg.org/mangos/v3"
	"go.nanomsg.org/mangos/v3/protocol"
	"go.nanomsg.org/mangos/v3/protocol/pull"
	"go.nanomsg.org/mangos/v3/protocol/push"
	"google.golang.org/protobuf/proto"
)

// TestNew tests socket creation and options validation.
func TestNew(t *testing.T) {
	tests := []struct {
		name    string
		newSock sockets.SocketFunc
		opts    []sockets.Option
		err     error
	}{
		{
			name:    "valid socket no options",
			newSock: push.NewSocket,
			opts:    nil,
		},
		{
			name:    "valid socket with options",
			newSock: push.NewSocket,
			opts: []sockets.Option{
				{
					Key:   mangos.OptionSendDeadline,
					Value: 1 * time.Second,
				},
			},
		},
		{
			name: "invalid socket",
			newSock: sockets.SocketFunc(func() (protocol.Socket, error) {
				return nil, sockets.ErrInvalidSocket
			}),
			opts: nil,
			err:  sockets.ErrInvalidSocket,
		},
		{
			name:    "invalid options",
			newSock: push.NewSocket,
			opts: []sockets.Option{
				{
					Key:   "invalid",
					Value: "invalid",
				},
			},
			err: sockets.ErrInvalidOption,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sock, err := sockets.New(tt.newSock, tt.opts...)
			if err == nil {
				sockets.Close(sock)
			}

			testutil.AssertError(t, err, tt.err)
		})
	}
}

// TestClose tests that the socket is closed correctly.
func TestClose(t *testing.T) {
	sock, err := sockets.New(push.NewSocket)
	if err != nil {
		t.Fatalf("sockets.New() = %v", err)
	}

	sockets.Close(sock)

	// socket is already closed
	err = sock.Close()
	testutil.AssertError(t, err, mangos.ErrClosed)
}

// TestSendMessage tests message sending and marshaling.
func TestSendMessage(t *testing.T) {
	tests := []struct {
		name        string
		newSock     sockets.SocketFunc
		opts        []sockets.Option
		message     proto.Message
		wantElapsed time.Duration
		err         error
	}{
		{
			name:    "message queued",
			newSock: push.NewSocket,
			message: &pb.Dummy{
				Data: "123",
			},
		},
		{
			name:    "invalid message",
			newSock: push.NewSocket,
			message: &pb.Dummy{
				Data: string([]byte{0xF0, 0x90, 0x8D}),
			},
			err: sockets.ErrInvalidMessage,
		},
		{
			name:    "invalid socket",
			newSock: pull.NewSocket,
			message: &pb.Dummy{
				Data: "123",
			},
			err: mangos.ErrProtoOp,
		},
		{
			name:    "timeout",
			newSock: push.NewSocket,
			opts: []sockets.Option{
				{
					Key: mangos.OptionSendDeadline,
					// fake time is used
					Value: 5 * time.Second,
				},
				{
					Key:   mangos.OptionWriteQLen,
					Value: 0,
				},
			},
			message: &pb.Dummy{
				Data: "123",
			},
			wantElapsed: 5 * time.Second,
			err:         mangos.ErrSendTimeout,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				sock, err := sockets.New(tt.newSock, tt.opts...)
				if err != nil {
					t.Fatalf("sockets.New() = %v", err)
				}
				defer sockets.Close(sock)

				start := time.Now()

				err = sockets.SendMessage(sock, tt.message)
				testutil.AssertError(t, err, tt.err)
				testutil.AssertEqual(t, time.Since(start), tt.wantElapsed)

			})
		})
	}

	// separate case for sending a message on a closed socket
	t.Run("closed socket", func(t *testing.T) {
		sock, err := sockets.New(push.NewSocket)
		if err != nil {
			t.Fatalf("sockets.New() = %v", err)
		}
		sockets.Close(sock)

		err = sockets.SendMessage(sock, &pb.Dummy{})
		testutil.AssertError(t, err, mangos.ErrClosed)
	})
}

// TestReceiveMessage tests ReceiveMessage errors.
func TestReceiveMessage(t *testing.T) {
	tests := []struct {
		name        string
		newSock     sockets.SocketFunc
		opts        []sockets.Option
		wantElapsed time.Duration
		err         error
	}{
		{
			name:    "invalid socket",
			newSock: push.NewSocket,
			opts:    nil,
			err:     mangos.ErrProtoOp,
		},
		{
			name:    "timeout",
			newSock: pull.NewSocket,
			opts: []sockets.Option{
				{
					Key:   mangos.OptionRecvDeadline,
					Value: 5 * time.Second,
				},
			},
			wantElapsed: 5 * time.Second,
			err:         mangos.ErrRecvTimeout,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				sock, err := sockets.New(tt.newSock, tt.opts...)
				if err != nil {
					t.Fatalf("sockets.New() = %v", err)
				}
				defer sockets.Close(sock)

				start := time.Now()

				var dummy pb.Dummy
				err = sockets.ReceiveMessage(sock, &dummy)
				testutil.AssertError(t, err, tt.err)
				testutil.AssertEqual(t, time.Since(start), tt.wantElapsed)
			})
		})
	}

	// separate case for receiving a message on a closed socket
	t.Run("closed socket", func(t *testing.T) {
		sock, err := sockets.New(pull.NewSocket)
		if err != nil {
			t.Fatalf("sockets.New() = %v", err)
		}
		sockets.Close(sock)

		err = sockets.ReceiveMessage(sock, &pb.Dummy{})
		testutil.AssertError(t, err, mangos.ErrClosed)
	})
}

// TestSockets tests that ReceiveMessage correctly receives
// the message SendMessage sends.
func TestSockets(t *testing.T) {
	tests := []struct {
		name    string
		message *pb.Dummy
	}{
		{
			name: "full flow",
			message: &pb.Dummy{
				Data: "hello world",
			},
		},
		{
			name:    "nil message",
			message: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sender, receiver := socketstest.NewPair(t, push.NewSocket, pull.NewSocket)

			if err := sockets.SendMessage(sender, tt.message); err != nil {
				t.Fatalf("SendMessage() = %v", err)
			}

			var out pb.Dummy
			if err := sockets.ReceiveMessage(receiver, &out); err != nil {
				t.Fatalf("ReceiveMessage() = %v", err)
			}

			testutil.AssertEqual(t, out.GetData(), tt.message.GetData())
		})
	}

	// separate case for receiving an invalid proto message
	t.Run("invalid message", func(t *testing.T) {
		sender, receiver := socketstest.NewPair(t, push.NewSocket, pull.NewSocket)

		if err := sender.Send([]byte{0xF0, 0x90, 0x8D}); err != nil {
			t.Fatalf("Send() = %v", err)
		}

		var out pb.Dummy
		err := sockets.ReceiveMessage(receiver, &out)
		testutil.AssertError(t, err, sockets.ErrInvalidMessage)
	})
}
