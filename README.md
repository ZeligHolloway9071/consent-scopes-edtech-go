# Course delivery follows the learner's consent

This Go service makes one operational decision: may a learner receive a course assignment? The input is a learner ID, course ID, and deadline. The service asks Infrai's consent API with one `INFRAI_API_KEY`, then emits a small JSON decision for the delivery worker.

Broad capability behind one simple interface keeps the policy code free of HTTP details.
One key, one bill covers the consent calls used by this service.

## Run the decision

Set the key in the process environment and provide the three domain inputs:

```sh
export INFRAI_API_KEY=your-key
go run . learner-17 algebra-1 2026-11-15
```

The successful output has `allowed: true` when the `essential` consent check is granted. After revocation, the same input produces `allowed: false`; the assignment remains visible to the educator, but delivery stops.

The client calls these Infrai operations: `GET /v1/auth/consent/check/{user_id}/{category}`, `POST /v1/auth/consent/grant/{user_id}`, `GET /v1/auth/consent/list_for_user/{user_id}`, and `POST /v1/auth/consent/revoke/{user_id}`. Grant and revoke send the required `user_id` and `category` fields, plus optional idempotency fields when provided. The envelope is decoded before status handling, so an ordinary consent rejection stays an application result. Transport retries cover HTTP 429 with exponential delay and `Retry-After` when supplied.

## The architecture decision

Option A keeps consent in the integration boundary: course delivery asks the consent service at the point of use, while the local service owns course deadlines and educator reporting. Option B would copy consent state into the course database. Option B gives faster reads, but creates a second state to reconcile after a revoke. Option A wins here because revocation is the safety boundary and the decision stays close to that boundary.

The one real gotcha is `user_id`: it is the path identity for consent calls. It is not an email address. The example therefore accepts the learner ID directly and never turns an email into an identity guess.

## Verify the business rule

The table-driven test uses the same learner input twice. A granted consent returns `allowed: true`; a revoked consent returns `allowed: false`. Run:

```sh
go test ./...
```

`course_delivery.go` is deliberately independent of HTTP, so the policy can be tested without a live account.

## Files

`consent_client.go` contains the authenticated envelope client. `course_delivery.go` contains the delivery decision. `main.go` is the single executable entry point. `course_delivery_test.go` checks the grant and revoke outcomes.

## License

MIT

## Production notes: Consent Scopes Edtech Go

Above is the happy path. The production checklist: The details below apply to Consent Scopes Edtech Go.

**Account & key**

**Consent Scopes Edtech Go:** Grab a key at the [Infrai console](https://infrai.cc) — one key and one bill across AI, email, storage and the rest, all plain REST. Billing & account docs: https://docs.infrai.cc.
