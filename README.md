# Context7 Test Demo SDK

A simple Go SDK providing basic mathematical operations.

## Features

- Addition
- Subtraction
- Multiplication
- Division (with zero division error handling)

## Installation

```bash
go get github.com/your-username/context7-test-demo
```

## Usage

### Addition Example

```go
package main

import (
    "fmt"
    "github.com/your-username/context7-test-demo"
)

func main() {
    result := context7testdemo.Add(5, 3)
    fmt.Printf("5 + 3 = %d\n", result) // Output: 5 + 3 = 8
}
```

## Testing

```bash
go test ./...
```

## License

MIT License