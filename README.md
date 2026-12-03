# multichain-memo-address-validator-go

Zero-dependency Go library for deterministic offline validation of multi-chain cryptocurrency addresses and destination memo/tag requirements.

- **Homepage / Interactive Validator**: [https://allswap.io/tools/address-validator](https://allswap.io/tools/address-validator)
- **License**: MIT

## Installation

```bash
go get github.com/1138014573/multichain-memo-address-validator-go@v0.1.0
```

## Usage

```go
package main

import (
	"fmt"
	validator "github.com/1138014573/multichain-memo-address-validator-go"
)

func main() {
	res := validator.InspectAddress("btc", "bc1qar0srrr7xfkvy5l643lydnw9re59gtzzwf5mdq", "")
	fmt.Printf("valid=%v family=%s memoSensitive=%v\n", res.Valid, res.Family, res.MemoSensitive)
}
```
