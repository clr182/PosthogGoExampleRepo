package main

import (
	"context"
    "log"
    "os"
	"net/http"
	"time"
    posthog "github.com/posthog/posthog-go"
)

type timeoutTransport struct { 
	rt http.RoundTripper
	timeout time.Duration
}

func (t *timeoutTransport) RoundTrip(req *http.Request) (*http.Response, error) {
    ctx, cancel := context.WithTimeout(req.Context(), t.timeout)
    defer cancel()
    return t.rt.RoundTrip(req.WithContext(ctx))
}

func main() {
    client, err := posthog.NewWithConfig(
		os.Getenv("POSTHOG_API_KEY"),
        posthog.Config{
			PersonalApiKey: "YOUR-API-KEY",
            Endpoint: "YOUR-HOST",
			Transport: &timeoutTransport{
				rt: http.DefaultTransport,
				timeout: 60 * time.Second,
			},
			Interval: 250 * time.Millisecond,
			BatchSize: 100,
        },
    )
    if err != nil {
        log.Fatal(err)
    }
    defer client.Close()

    client.Enqueue(posthog.Capture{
        DistinctId: "testuser",
        Event: "go test event",
        Properties: map[string]interface{}{
            "hello": "world",
        },
    })

    log.Println("Event sent")
}
