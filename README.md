# Cynco Go SDK

[![Go Reference](https://pkg.go.dev/badge/github.com/cynco-labs/cynco-go.svg)](https://pkg.go.dev/github.com/cynco-labs/cynco-go)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

The official Go client for the [Cynco REST API](https://github.com/cynco-labs/openapi).

This package currently provides a tested low-level client for authenticated JSON requests. Typed resource clients will be generated from the OpenAPI specification in a future release.

## Installation

```bash
go get github.com/cynco-labs/cynco-go
```

## Usage

```go
package main

import (
	"context"
	"fmt"
	"net/http"

	cynco "github.com/cynco-labs/cynco-go"
)

func main() {
	client := cynco.New("cak_your_api_key")

	var response struct {
		Success bool `json:"success"`
		Data    []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"data"`
	}

	err := client.Do(
		context.Background(),
		http.MethodGet,
		"/customers?limit=20",
		nil,
		&response,
	)
	if err != nil {
		panic(err)
	}

	fmt.Println(response.Data)
}
```

## Configuration

```go
client := cynco.New(
	"cak_your_api_key",                    // or use CYNCO_API_KEY
	cynco.WithBaseURL("https://app.cynco.io/api/v1"),
	cynco.WithTimeout(30*time.Second),
)
```

For non-2xx responses, `Do` returns `*cynco.APIError` with status, API error code, message, details, request ID, and raw response body.

## Resources

- [API Reference](https://github.com/cynco-labs/openapi)
- [TypeScript SDK](https://github.com/cynco-labs/cynco-node)
- [MCP Server](https://github.com/cynco-labs/cynco-mcp)

## License

MIT
