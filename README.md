# determinationdata-statutory-desk (Go module)

Statutory Desk client and MCP bridge entry points for zero-upload public-registry entity screening.

- Module path: `github.com/kolwqaj9-cpu/determinationdata-statutory-desk`
- Certificate gate: https://determinationdata.com/statutory-desk/?sku=DD-LINTER-149&gate=certificate&src=pkg_go_dev
- Facts: 56,037-key offline index, 1 free decrypted hit, $149 card / $1,980 wire, Ed25519 offline certificate

```go
import statutorydesk "github.com/kolwqaj9-cpu/determinationdata-statutory-desk"
url := statutorydesk.GateURL("pkg_go_dev")
```

Thin wrapper only: no bundled dataset, no paid data shipped; the gate above issues the certificate tier.
