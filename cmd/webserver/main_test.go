package main

import (
	"context"
	"io"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
)

func freeAddress(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer func() { _ = listener.Close() }()
	return listener.Addr().String()
}

func TestServeStopsWhenSignalComesFirst(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for range 20 {
		done := make(chan error, 1)
		go func() {
			done <- serve(ctx, fiber.New(fiber.Config{DisableStartupMessage: true}), freeAddress(t), time.Second)
		}()
		select {
		case err := <-done:
			require.NoError(t, err)
		case <-time.After(5 * time.Second):
			require.Fail(t, "an early stop signal was lost")
		}
	}
}

func TestServeFinishesOpenRequests(t *testing.T) {
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	entered := make(chan struct{})
	app.Get("/", func(c *fiber.Ctx) error {
		close(entered)
		time.Sleep(500 * time.Millisecond)
		return c.SendString("finished")
	})
	address := freeAddress(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	served, body := make(chan error, 1), make(chan string, 1)
	go func() { served <- serve(ctx, app, address, 5*time.Second) }()
	require.Eventually(t, func() bool {
		conn, err := net.Dial("tcp", address)
		if err == nil {
			_ = conn.Close()
		}
		return err == nil
	}, 5*time.Second, 10*time.Millisecond)
	go func() {
		res, err := (&http.Client{Transport: &http.Transport{DisableKeepAlives: true}}).Get("http://" + address)
		if err != nil {
			body <- err.Error()
			return
		}
		defer func() { _ = res.Body.Close() }()
		content, _ := io.ReadAll(res.Body)
		body <- string(content)
	}()
	<-entered
	cancel()
	require.NoError(t, <-served)
	require.Equal(t, "finished", <-body)
}

func TestServeReportsBusyPort(t *testing.T) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	require.NoError(t, err)
	defer func() { _ = listener.Close() }()
	require.Error(t, serve(context.Background(), fiber.New(), listener.Addr().String(), time.Second))
}
