# Contributing

Edit schemas in `proto/`, run `mise run generate`, and commit the regenerated
`gen/` in the same change.

```bash
mise install
mise run generate
mise run verify
CONTRACTS_BASE_REF=origin/main mise run compatibility:check
```

Pull requests explain compatibility or migration risk.
[compatibility.go](./internal/workflowpolicy/compatibility.go) owns the breaking
marker and compatibility checks. A marked field rename must preserve the
canonical JSON key with `json_name`. Plan a separate migration before changing
the binary or JSON wire format.

TypeScript consumer setup: [verify-consumers-ts](./mise.toml).

Keep the Go module, Buf package prefix and generated imports aligned with
the release major. [Main](./.github/workflows/main.yml) uses the
[npm preversion check](./tools/check-release/main.go) before tagging.
