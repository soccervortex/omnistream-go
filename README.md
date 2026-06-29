# omnistream-go

The universal OmniStream SDK for Go. One Omni key reaches every API on the marketplace.

```bash
go get github.com/soccervortex/omnistream-go
```

```go
package main

import (
	"fmt"

	omnistream "github.com/soccervortex/omnistream-go"
)

func main() {
	omni := omnistream.New("omni_live_...") // your Omni key

	status, err := omni.Call("skinapi", "status", nil, nil)
	if err != nil {
		panic(err)
	}
	items, _ := omni.Call("skinapi", "items-search", map[string]string{"q": "ak 47"}, nil)
	fmt.Println(string(status))
	fmt.Println(string(items))
}
```

`Call(slug, operation, params, body)` proxies through the OmniStream gateway. Pass a non-nil
`body` to send a POST. Use `omnistream.WithBase(token, base)` to target a different gateway.
