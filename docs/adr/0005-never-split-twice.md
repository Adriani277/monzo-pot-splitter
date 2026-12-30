# Never split the same Income Payment twice

Monzo retries webhooks, schedule runs overlap a 3-day look-back, and the box running it can lose its disk, so double-splitting a salary is the main risk. Every **Split** is keyed on the Monzo transaction ID with a unique constraint in SQLite; each pot deposit uses a dedupe ID of transaction ID plus rule so a crashed split resumes without repeating moves; a "split done" note is written onto the Monzo transaction itself and checked before acting, so the guard survives a lost database; and payments dated before the setup date are always ignored.

## Consequences

- A split saves a snapshot of the rules it started with and keeps using them if `config.json` changes mid-way.
- Reversed payments are never unwound automatically; the service only alerts.
