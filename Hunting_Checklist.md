# API Security Assessment Checklist (OWASP API Top 10)

## 1. Object & Function-Level Authorization (`API1` / `API5`)
- [ ] Test every `/resources/{id}` and nested sub-resource across two distinct low-privilege tokens (`User A` vs `User B`).
- [ ] Test administrative actions (`POST`, `PUT`, `DELETE`, role-assignment endpoints) using standard user tokens and unauthenticated requests.
- [ ] Check UUID/numeric ID predictability and batch endpoints (`POST /bulk`, GraphQL aliases) for partial authorization bypass.

## 2. Authentication, OAuth2 & Session Lifecycle (`API2`)
- [ ] Verify logout, password reset, and privilege changes immediately revoke existing JWT/refresh/WebSocket sessions.
- [ ] Check step-up authentication flows (2FA / email verification gates) to ensure sensitive actions cannot be invoked directly with pre-step-up tokens.
- [ ] Inspect OAuth `redirect_uri` and `state` handling for open-redirect or token leakage.

## 3. Property-Level Authorization & Mass Assignment (`API3`)
- [ ] Replay `GET` response properties (`role`, `is_admin`, `verified`, `balance`, `plan`) inside `POST`/`PATCH`/`PUT` JSON bodies.
- [ ] Confirm strict schema decoding (`DisallowUnknownFields` / `additionalProperties: false`) rejects undocumented fields.

## 4. Resource Consumption, Rate Limiting & Business Flows (`API4` / `API6`)
- [ ] Verify `Idempotency-Key` enforcement and race-condition resilience (parallel HTTP/2 single-packet requests on checkout, coupon, or transfer routes).
- [ ] Check pagination `limit`/`page_size` upper bounds, request body size caps, and GraphQL query depth/alias limits.
