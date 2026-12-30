# monzo-pot-splitter

monzo-pot-splitter is a small self-hosted Go service that automatically splits an incoming payment (for example a salary that Monzo's salary sorter does not support) into Monzo pots using the Monzo developer API. Split rules live in `config.json` as an ordered list of fixed amounts or percentages of the payment. The service can be triggered by a webhook or a daily schedule, includes a dry-run mode, and is designed with strong never-split-twice guarantees.

The project language is in [GLOSSARY.md](GLOSSARY.md), and the design decisions are in [docs/adr/](docs/adr/).

The Monzo developer API is personal-use only, so each user creates their own Monzo developer client. This project is released under the MIT licence.

## Getting started (read-only)

This first slice only reads from Monzo. It never deposits or withdraws from a pot, annotates a transaction, creates feed items, or registers webhooks. The only non-GET calls are `POST /oauth2/token` (login and refresh) and `POST /oauth2/logout`, which invalidates the access token. Token grants retry on `429` only, because authorization codes and refresh tokens are single-use.

### 1. Create a confidential Monzo client

1. Open [https://developers.monzo.com](https://developers.monzo.com) and create a **confidential** client. Confidential clients receive refresh tokens.
2. Set the redirect URL to `http://localhost:8080/callback` (or another localhost URL you will put in `MONZO_REDIRECT_URI`).
3. Note the client ID and client secret.

### 2. Set environment variables

Secrets stay in the environment, never in `config.json` ([ADR 0004](docs/adr/0004-json-config-sqlite-state.md)).

```bash
export MONZO_CLIENT_ID=...
export MONZO_CLIENT_SECRET=...
export MONZO_REDIRECT_URI=http://localhost:8080/callback   # default
# optional: export MPS_DATA_DIR="$HOME/Library/Application Support/monzo-pot-splitter"
```

On macOS the default data directory is `~/Library/Application Support/monzo-pot-splitter`. Elsewhere it is `$XDG_DATA_HOME/monzo-pot-splitter`, or `~/.local/share/monzo-pot-splitter`. The directory is created with mode `0700`. Tokens live in `state.db` with mode `0600`.

Optional rate-limit overrides: `MPS_RATE_PER_SECOND` (default `1`) and `MPS_RATE_BURST` (default `5`).

### 3. Build and log in

```bash
go build -o monzo-pot-splitter ./cmd/monzo-pot-splitter
./monzo-pot-splitter login
```

`login` starts a local server on the redirect URI, prints the Monzo auth URL, and on macOS tries to open it with `open`. Monzo emails a magic link as part of login. After the browser redirects back, approve access in the Monzo app. Until you approve, API calls return `403`; `login` polls `/ping/whoami` and `/accounts` every 5 seconds for up to 5 minutes.

### 4. Read account data

```bash
./monzo-pot-splitter whoami
./monzo-pot-splitter accounts
./monzo-pot-splitter balance
./monzo-pot-splitter pots
./monzo-pot-splitter transactions --since 3d
./monzo-pot-splitter --json transactions
./monzo-pot-splitter logout
```

If you have more than one open `uk_retail` account, pass `--account`. Amounts are integer pence, printed as `£1,234.56`. `transactions` marks incoming payments (`amount > 0`) and shows the counterparty name, description and transaction id, which the later Income Payment matcher will need.

## Rate limits and history

Monzo documents no numeric quota, only `429 Too Many Requests`. Community reports show 429s after roughly 30 requests in 5 minutes, lasting 10 minutes or more. This client therefore:

- shares one token-bucket limiter across every call (default 1 request/second, burst 5);
- retries `429` and `5xx`/`504` with exponential backoff and jitter, honouring `Retry-After` when present, up to 5 attempts;
- never retries other `4xx` responses;
- logs each retry.

See [ADR 0006](docs/adr/0006-client-side-monzo-rate-limit.md).

After you authenticate, Monzo allows a full transaction history fetch for **5 minutes**. After that window, only the last **90 days** of transactions can be read.

## Development

```bash
go vet ./...
go test ./...
CGO_ENABLED=0 go build -o monzo-pot-splitter ./cmd/monzo-pot-splitter
```

The SQLite driver is pure Go (`modernc.org/sqlite`), so the binary does not need cgo. The CLI uses [Cobra](https://github.com/spf13/cobra) for commands, flags and help.

Code is split into three layers ([ADR 0007](docs/adr/0007-program-interpreter-service.md)):

- **Service** (`internal/service/...`): IO only, such as Monzo HTTP, SQLite, config, login callback and printing.
- **Interpreter** (`internal/interpreter`): one business job each, depending only on services.
- **Program** (`internal/program`): chains interpreters and handles their errors. `main` wires the layers.
