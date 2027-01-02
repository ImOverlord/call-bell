package main

import (
	"io"
	"net"
	"net/http"
	"os"
	"syscall"
	"testing"
	"time"

	"ImOverlord/call-bell/internal/notification"

	"github.com/labstack/echo/v5"
)

// TestServeAnswersCurrentRequestOnSignal must not run in parallel with other
// tests, as it sends signals to the whole test process.
func TestServeAnswersCurrentRequestOnSignal(t *testing.T) {
	for _, sig := range []syscall.Signal{syscall.SIGINT, syscall.SIGTERM} {
		t.Run(sig.String(), func(t *testing.T) {
			received := make(chan struct{})
			release := make(chan struct{})
			handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				close(received)
				<-release
				_, _ = io.WriteString(w, "sent")
			})
			addr := make(chan string, 1)
			served := make(chan error, 1)
			go func() {
				served <- serve(echo.StartConfig{
					Address:          "127.0.0.1:0",
					HideBanner:       true,
					HidePort:         true,
					ListenerAddrFunc: func(a net.Addr) { addr <- a.String() },
				}, handler)
			}()
			target := receive(t, addr)

			answer := make(chan string, 1)
			go func() {
				res, err := http.Post("http://"+target, "", nil)
				if err != nil {
					answer <- err.Error()
					return
				}
				defer res.Body.Close()
				body, _ := io.ReadAll(res.Body)
				answer <- string(body)
			}()
			receive(t, received)

			process, err := os.FindProcess(os.Getpid())
			if err != nil {
				t.Fatal(err)
			}
			if err = process.Signal(sig); err != nil {
				t.Fatal(err)
			}
			waitUntilRefused(t, target)
			select {
			case err = <-served:
				t.Fatalf("serve returned before the request was answered: %v", err)
			default:
			}

			close(release)
			if got := receive(t, answer); got != "sent" {
				t.Errorf("answer = %q, want %q", got, "sent")
			}
			if err = receive(t, served); err != nil {
				t.Errorf("serve returned %v, want nil", err)
			}
		})
	}
}

func TestServeReturnsStartError(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	if err = serve(echo.StartConfig{Address: listener.Addr().String()}, http.NotFoundHandler()); err == nil {
		t.Error("expected an error for a port in use")
	}
}

func TestShutdownTimeoutFitsSlowCallAndDocker(t *testing.T) {
	const dockerStopTimeout = 10 * time.Second
	if call := notification.NewHTTPClient().Timeout; shutdownTimeout <= call {
		t.Errorf("shutdownTimeout is %s, want more than the %s of a call", shutdownTimeout, call)
	}
	if shutdownTimeout >= dockerStopTimeout {
		t.Errorf("shutdownTimeout is %s, want less than %s", shutdownTimeout, dockerStopTimeout)
	}
}

// receive returns the next value of ch and fails the test if none comes.
func receive[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case value := <-ch:
		return value
	case <-time.After(5 * time.Second):
		t.Fatal("timed out")
		panic("unreachable")
	}
}

// waitUntilRefused returns once addr no longer accepts connections.
func waitUntilRefused(t *testing.T, addr string) {
	t.Helper()
	for range 500 {
		conn, err := net.Dial("tcp", addr)
		if err != nil {
			return
		}
		_ = conn.Close()
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("the server still accepts connections")
}
