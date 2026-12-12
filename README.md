# API Security Audit Checklist & Go Defensive Middleware

Practical OWASP API Top 10 audit notes paired with a zero-dependency Go `net/http` defensive middleware (`apisec`) covering Content-Type enforcement, body-size limits, GraphQL introspection blocking, and mass-assignment rejection (`DisallowUnknownFields`).

## Included Components
- `api_guard.go` & `api_guard_test.go` — Standard-library Go HTTP middleware & strict JSON decoder mitigating mass assignment (`API3:2023`), unrestricted resource payloads (`API4:2023`), and exposed GraphQL introspection (`API8:2023`).
- `Hunting_Checklist.md` — Field checklist for auditing REST, GraphQL, and WebSocket APIs (BOLA/IDOR, BFLA, broken token revocation, and mass assignment).
- `Tools_List.md` & `Roadmap.md` — Reference tooling and study sequence.

## Verify Locally

```bash
go vet ./...
go test -race -v ./...
```
