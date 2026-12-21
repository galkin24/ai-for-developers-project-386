package main

import (
	"context"
	"strings"
	"testing"
)

func TestRunStopsOnInvalidAppNow(t *testing.T) {
	t.Setenv("APP_NOW", "завтра в десять")
	t.Setenv("HTTP_PORT", "0")
	t.Setenv("GRPC_PORT", "0")
	// Отменённый контекст: если run всё же запустит сервер, он сразу остановится, а не повесит тест.
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	err := run(ctx)
	if err == nil {
		t.Fatal("run: want error for invalid APP_NOW")
	}
	if !strings.Contains(err.Error(), "APP_NOW") {
		t.Fatalf("error %q should name APP_NOW", err)
	}
}
