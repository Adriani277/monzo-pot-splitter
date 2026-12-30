# Money moves happen only in a deterministic backend

Moving salary between accounts must be predictable, fast and free per run, and Monzo's webhook and refresh token need an always-on server that can keep a secret. So all splitting logic lives in a Go backend service. Any web page, TUI or AI assistant only edits rules and reads history through the backend; none of them call Monzo's money-moving endpoints.

## Considered Options

- **Logic in a web frontend**: rejected, a page only runs while open, can't receive webhooks, and would expose the refresh token.
- **AI assistant makes the Monzo calls**: rejected for the money path because its output isn't guaranteed to be identical for identical input, it adds latency and per-run cost. Kept as an optional chat layer for editing rules.
