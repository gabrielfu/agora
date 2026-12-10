# Security

Refire is a local terminal client. It stores request definitions (including auth fields) on disk and sends HTTP requests the user configures.

## Authentication (request credentials)

| Kind | How it is sent | Defined in |
| --- | --- | --- |
| None | Nothing attached | `internal.AuthNone` |
| API key | Header or query parameter | `AuthAPIKey` + `In` |
| Basic | `Authorization: Basic ...` | `AuthBasic` |
| Bearer | `Authorization: Bearer ...` | `AuthBearer` |
| Legacy scalar | Raw `Authorization` value until a kind is chosen | `Auth.Legacy` |

There is no multi-user auth model for the app itself. Whoever can read the workspace files can read saved credentials.

## Secrets Management

- **Storage:** Request YAML under the active workspace (Refire home). Values are local files, not a vault.
- **Rotation:** Manual — edit or replace the saved request auth fields.
- **Access:** Local OS user permissions on the Refire home directory. Agents and CI should use disposable `REFIRE_HOME` paths and never commit real credentials.

## Threat Model

| Threat | Mitigation | Status |
| --- | --- | --- |
| Accidental commit of saved auth | Keep data under Refire home; use scratch `REFIRE_HOME` in tests/dev | In place |
| SSRF / unexpected egress | User-controlled URLs; treat the binary as a general HTTP client | Accepted (local tool) |
| Credential leakage in screenshots/logs | Avoid logging auth headers/bodies in new code | Prefer |
| Supply-chain on deps | Review `go.mod` / releases; Dependabot optional | Manual |

## Dependencies

- Security-relevant libraries: Go `net/http`, `encoding/base64`, YAML codec for request files.
- Update policy: manual `go get` / release review.

## Incident Response

- Treat a leaked workspace directory like a leaked password manager export for those APIs: rotate affected tokens/keys.
- Report project security issues via the repository's GitHub security advisory or maintainer contact.
