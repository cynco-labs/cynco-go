# Cynco Go SDK

[![Go Reference](https://pkg.go.dev/badge/github.com/cynco-labs/cynco-go.svg)](https://pkg.go.dev/github.com/cynco-labs/cynco-go)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

The official Go SDK for the [Cynco API](https://github.com/cynco-labs/openapi).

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

    "github.com/cynco-labs/cynco-go"
)

func main() {
    client := cynco.New("cy_...")

    invoice, err := client.Invoices.Create(context.Background(), &cynco.InvoiceCreateParams{
        Customer: "cus_abc123",
        Items: []cynco.Item{
            {Description: "Consulting", Amount: 5000},
        },
    })
    if err != nil {
        panic(err)
    }

    fmt.Println(invoice.ID)
}
```

## Configuration

```go
client := cynco.New(
    "cy_...",                              // or use CYNCO_API_KEY env var
    cynco.WithBaseURL("..."),              // optional
    cynco.WithTimeout(30 * time.Second),   // optional
)
```

## Resources

- [API Reference](https://github.com/cynco-labs/openapi)
- [Quickstart Guide](https://github.com/cynco-labs/quickstart)
- [TypeScript SDK](https://github.com/cynco-labs/cynco-node)
- [Python SDK](https://github.com/cynco-labs/cynco-python)

## License

MIT
