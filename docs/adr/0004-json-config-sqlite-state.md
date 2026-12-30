# Rules in config.json, app data in SQLite

Users edit and share their Split Rules, so they live in a plain `config.json` with no secrets in it; Monzo client credentials come from environment variables. Tokens, handled payments and split history are owned by the app and kept in a SQLite file (pure-Go driver, so it is still a single binary) that users never edit by hand.
