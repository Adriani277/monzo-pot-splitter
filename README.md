# monzo-pot-splitter

monzo-pot-splitter is a small self-hosted Go service that automatically splits an incoming payment (for example a salary that Monzo's salary sorter does not support) into Monzo pots using the Monzo developer API. Split rules live in `config.json` as an ordered list of fixed amounts or percentages of the payment. The service can be triggered by a webhook or a daily schedule, includes a dry-run mode, and is designed with strong never-split-twice guarantees.

Status: design phase, no code yet. The project language is in [GLOSSARY.md](GLOSSARY.md), and the design decisions are in [docs/adr/](docs/adr/).

The Monzo developer API is personal-use only, so each user creates their own Monzo developer client. This project is released under the MIT licence.
