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

# DD-FRESH-JUR-US-CT-BURST-7D-990 — Full Corporate Entity Fingerprint Index (Public Verification Layer)

**Publisher:** Strata Data LLC (dba Determination Data) · Business entities only · Non-FCRA · Zero natural-person PII

This public layer exposes **all 262 matched corporate entity fingerprints** from the `DD-FRESH-JUR-US-CT-BURST-7D-990` statutory cross-source reconciliation volume, so compliance engineers can run an exact local blind collision against their own vendor ledger without uploading a single name.

| Field | Public value |
|---|---|
| `entity_fingerprint` | SHA-256 derived 16-hex normalized corporate key |
| `masked_key_prefix` | First 8 hex chars for lookup sharding |
| `jurisdiction` | Sovereign statutory jurisdiction |
| `red_flag_tier` | `CROSS_SOURCE_RED_FLAG` / `SINGLE_SOURCE_WATCH` |
| `hit_source_count` | Number of orthogonal statutory sources agreeing |
| `enforcement_case_id` | `[LOCKED_TIER_149]` |
| `penalty_usd_equiv` | `[LOCKED_TIER_149]` |
| `parent_ultimate_lei` | `[LOCKED_TIER_149]` |
| `statutory_source_uri` | `[LOCKED_TIER_149]` |
| `cross_source_hard_key` | `[LOCKED_TIER_149]` |

## Single-Source Normal vs Cross-Source Contradiction (Corporate Entities)
- Jurisdiction `US_CT`: single-source corporate registry = Active / Good Standing; cross-agency orthogonal alignment = adverse statutory signal. `enforcement_case_id` / `penalty_usd_equiv` / `parent_ultimate_lei` / `statutory_source_uri` = `[LOCKED_TIER_149]`.
- Jurisdiction `US_CT`: single-source corporate registry = Active / Good Standing; cross-agency orthogonal alignment = adverse statutory signal. `enforcement_case_id` / `penalty_usd_equiv` / `parent_ultimate_lei` / `statutory_source_uri` = `[LOCKED_TIER_149]`.

## Unlock the Full Orthogonal Workpaper ($149 One-Time Software Tool License)
https://determinationdata.com/checkout/mor?sku=DD-FRESH-JUR-US-CT-BURST-7D-990&gate=certificate&src=bait_github_flagship-dd-fresh-jur-us-ct-burst-7d-990

Pure static · Zero external links · Zero macros · 100% local air-gapped execution · SHA-256 lineage + timestamp proof + Ed25519 signed audit deliverable. Under the $200/$250 corporate-card small-software expense threshold; no vendor onboarding approval required.
