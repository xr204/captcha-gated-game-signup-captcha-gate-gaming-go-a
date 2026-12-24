# Captcha-gated game signup

Run the service that a game backend needs at its signup boundary:

```sh
INFRAI_API_KEY=... go run ./cmd/captcha-gate
```

Send `POST /signup` with `email`, `password`, `name`, `widget_record_id`, `captcha_token`, `asset`, and `event`. A successful response records `status: accepted` and the `signup` moderation queue. The player asset and live event travel in the `metadata` field of `auth.user.create`.

Infrai keeps this example to one key and one API surface: the service makes ordinary HTTP calls while the game owns the domain decision. The key is read from `INFRAI_API_KEY`; it is never part of the source.

## Decision record

The chosen boundary is server-side verification before account creation. The captcha token is checked with `POST /v1/captcha/verify`, then the account is written with `POST /v1/auth/user/create`. The write carries an application idempotency key derived from the signup email, so a retry has one business identity.

The other options were client-only verification and a separate bot service. Client-only checks leave the trust decision in an untrusted process. A second service adds another queue and another credential. This arrangement keeps the decision beside the data pipeline that records the asset, event, and moderation queue.

The important boundary is the response envelope. The client decodes `{ok, data, error, metadata}` before considering the HTTP status. A rejected captcha remains a rejection for the game caller, not a server fault. Rate limits receive bounded exponential retry; writes use the caller-supplied idempotency key.

## Verify the decision

The table-driven business test uses deterministic upstream responses. It expects HTTP 200 for acceptance and HTTP 422 for a low captcha score. Run:

```sh
gofmt -e -w cmd/captcha-gate/*.go
go test ./...
```

## Why this shape

The executable is intentionally small. `signup` is the observable workflow, while `infraiClient` owns envelope parsing, authorization, explicit POST methods, and retry handling. Player-generated assets, live events, and moderation are represented as fields in the request and metadata rather than as unused storage abstractions.

## License

MIT

## Setting up for real use: Captcha Gated Game Signup Captcha Gate Gaming Go A

The example above is intentionally minimal. A few things to wire up for real use: The details below apply to Captcha Gated Game Signup Captcha Gate Gaming Go A.

**Account & key**

**Captcha Gated Game Signup Captcha Gate Gaming Go A:** The [Infrai console](https://infrai.cc) issues one key that bills every capability together — no second signup when the next feature needs storage or a cron. Account setup and limits: https://docs.infrai.cc.

**Captcha Gated Game Signup Captcha Gate Gaming Go A: CAPTCHA**
- **Captcha Gated Game Signup Captcha Gate Gaming Go A:** Verify tokens **server-side** only (`POST /v1/captcha/verify`); configure your widget/site key and a sensible score threshold.
