# determinationdata-statutory-desk (Go module)

Statutory Desk client and MCP bridge entry points for zero-upload public-registry entity screening.

- Module path: `github.com/kolwqaj9-cpu/determinationdata-statutory-desk`
- Certificate gate: https://determinationdata.com/statutory-desk/?sku=DD-LINTER-149&gate=certificate&src=pkg_go_dev
- Facts: 56,037-key offline index, 1 free decrypted hit, $149 card / $149 wire, Ed25519 offline certificate

```go
import statutorydesk "github.com/kolwqaj9-cpu/determinationdata-statutory-desk"
url := statutorydesk.GateURL("pkg_go_dev")
```

Thin wrapper only: no bundled dataset, no paid data shipped; the gate above issues the certificate tier.

---

This repository carries no published SKU binding at this time. The dataset card previously hosted here was bound to a SKU that did not match this repository's subject matter (alphabetical batch assignment), so it has been withdrawn pending subject-matter verification.

---

## Instant remote SQL + MCP 676-shard teaser (2027-01)

Zero-download statutory screening: 676 base26 shards (`aa`–`zz`), desensitized (no names, no addresses, no natural persons), `<= 5` sample rows per SKU, every hit embeds a one-click `paddle_checkout_url` (`?src=mcp_sql_<shard>`).

```sql
-- DuckDB one-liner (HTTP range, no login)
SELECT entity_fingerprint, norm_org_prefix, n_jur, n_vert, total_rows, tags, paddle_checkout_url
FROM read_parquet('https://determinationdata.com/teaser_v24/circles/law.parquet')
WHERE tags = 'CROSS_AGENCY_CONTAGION' ORDER BY total_rows DESC LIMIT 50;
```

```bash
# MCP one-liner (<= 50 rows/call, executive_risk_summary on top, checkout link on every hit)
npx -y determinationdata-statutory-desk@latest shard --circle law
# Python equal (PyPI 2.6.0 / MCP risk-desk 0.7.1)
pip install -U determinationdata-statutory-desk && statutory-desk shard --circle law
pip install -U determinationdata-risk-desk && risk-desk shard --circle law
```

Top-6 circles: law / audit / eia / med / act / mar. Authority packs (methodology whitepaper + CITATION.cff + 25-row sample): Zenodo DOIs (published 2027-01-02) 10.5281/zenodo.25895720, 25895726, 25895733, 25895735, 25895739, 25895746.

