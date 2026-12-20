// Command smoke is the live smoke test: one /birth-chart call. It needs
// GANAKIX_API_KEY; GANAKIX_BASE_URL is optional. It never prints the key.
//
//	go run ./smoke
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/ganakix/ganakix-go"
)

// chart is a made-up chart, not a real person's birth details.
var chart = map[string]any{
	"datetime_utc": "1992-08-14T09:30:00Z",
	"latitude":     40.7128,
	"longitude":    -74.006,
	"timezone":     "America/New_York",
}

func main() { os.Exit(run()) }

func run() int {
	key := os.Getenv("GANAKIX_API_KEY")
	if key == "" {
		fmt.Fprintln(os.Stderr, "Set GANAKIX_API_KEY (and GANAKIX_BASE_URL for another server).")
		return 2
	}
	var opts []ganakix.Option
	if base := os.Getenv("GANAKIX_BASE_URL"); base != "" {
		opts = append(opts, ganakix.WithBaseURL(base))
	}
	c, err := ganakix.New(key, opts...)
	if err != nil {
		fmt.Println("failed:", err)
		return 1
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	reply, err := c.BirthChart(ctx, chart)
	var apiErr *ganakix.Error
	if errors.As(err, &apiErr) {
		fmt.Printf("failed: status=%d code=%s request_id=%s\n", apiErr.Status, apiErr.Code, apiErr.RequestID)
		return 1
	}
	if err != nil {
		fmt.Println("failed:", err)
		return 1
	}
	if reply["success"] != true || reply["data"] == nil {
		fmt.Println("failed: the reply has no data")
		return 1
	}
	data, _ := reply["data"].(map[string]any)
	fmt.Printf("ok: request_id=%v version=%v data fields=%d\n", reply["request_id"], reply["version"], len(data))
	return 0
}
