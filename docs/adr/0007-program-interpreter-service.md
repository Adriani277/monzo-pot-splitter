# Structure code as Program, Interpreter and Service

The owner thinks in Scala traits and classes, and asked for a layout that keeps IO, business logic and command chaining apart. Go uses interfaces as traits and structs as classes. Programs chain interpreters and handle their errors; they may call other programs, and they do not call services. Interpreters each do one job and depend only on services. Services are the IO layer and do not depend on programs or interpreters. `main` is the composition root that wires the three layers.

## Considered Options

- **Keep command logic in `internal/cli`**: rejected, it mixed HTTP, SQLite, printing and business rules in one package.
- **Classic Go `internal/app` service objects**: rejected, it does not match the requested Program / Interpreter / Service split.
