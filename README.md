# ganakix (Go)

A thin client for the Ganakix astrology API: one method per route, standard
library only.

> Preview release, version 0.1.0. Module path: `github.com/ganakix/ganakix-go`.

## Quickstart

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/ganakix/ganakix-go"
)

func main() {
	c, err := ganakix.New(os.Getenv("GANAKIX_API_KEY"))
	if err != nil {
		panic(err)
	}
	reply, err := c.Panchanga(context.Background(), map[string]any{
		"datetime_utc": "2024-06-15T04:00:00Z",
		"latitude":     51.5074,
		"longitude":    -0.1278,
		"timezone":     "Europe/London",
	})
	var apiErr *ganakix.Error
	if errors.As(err, &apiErr) {
		fmt.Println(apiErr.Status, apiErr.Code, apiErr.RequestID)
		return
	}
	fmt.Println(reply["data"])
}
```

POST routes take the request body (any value that marshals to JSON). GET
routes take their path and required query parameters as arguments, and the
optional ones in a `ganakix.Query`. Every method takes
`ganakix.WithRequestID(...)`. Options: `WithBaseURL`, `WithHTTPClient`.

## Develop

```sh
go vet ./... && go test ./...
```
