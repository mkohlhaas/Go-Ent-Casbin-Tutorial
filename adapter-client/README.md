# adapter-client — Step 1: Adapter owns its ent client

A complete, runnable tutorial showing how to combine **ent** (v0.14.6), **casbin** (v3.8.1), and the **casbin-ent-adapter** (v1.4.0) to build a Siebel-inspired, position-based access control system — without the obsolete `Primary Position` denormalization.

Go 1.27 • SQLite

This is **Step 1** of the tutorial. The `casbin-ent-adapter` opens and manages its own ent client via `entadapter.NewAdapter()`. The application opens a separate ent client for its domain entities. Both share the same SQLite file.

See the [root README](../README.md) for the full tutorial overview and a comparison with Step 2 (`app-client/`).

---

## Architecture

Two layers, cleanly separated:

| Layer | Question | Technology |
|---|---|---|
| **Responsibility → View** | Can this user open this screen? | casbin `p`/`g` policies via `casbin-ent-adapter` |
| **Position → Record** | Which records can this user see inside a view? | ent queries over a position hierarchy |

### Responsibility layer (casbin + ent adapter)

A **Responsibility** is a functional permission bundle (e.g. "Sales Manager"). It grants access to **Views** (UI screens/resources such as `account.view`). casbin policies are stored in the `CasbinRule` ent table through the `casbin-ent-adapter`.

```
p, Sales Manager, account.view, read
g, alice, Sales Manager
```

`e.Enforce("alice", "account.view", "read")` → `true`

### Position layer (ent, no Primary Position)

A **Position** is a node in the company hierarchy (tree). Users hold positions directly via a many-to-many edge — there is no denormalized `PrimaryPositionID` on `User`. Records (e.g. `Account`) are owned by exactly one `Position`. Visibility flows **downward**: if you hold a position, you can see records owned by that position or any of its descendants.

- Alice holds `North Region Rep` → sees `Acme Corp` (owned by North Region Rep)
- Bob holds `South Region Rep` → sees `Globex` (owned by South Region Rep)
- Charlie holds `Regional Manager` (parent of both regions) → sees both accounts

---

## Project layout

```
adapter-client/
├── go.mod / go.sum
├── main.go                  # runnable tutorial demo
├── rbac_model.conf          # casbin model definition (RBAC)
├── hybrid_test.go           # tests for visibility, tree traversal, no Primary Position
├── Makefile                 # gen/build/run/test/tidy/clean
├── ent/
│   ├── generate.go          # go generate entrypoint
│   ├── schema/
│   │   ├── view.go          # UI screens / resources
│   │   ├── position.go      # position tree (parent/children)
│   │   ├── user.go          # users hold many positions
│   │   └── account.go       # records owned by a position
│   └── (generated code - gitignored)
```

---

## Prerequisites

- Go 1.27
- For `make gen` (regenerating ent code): entc v0.14.6 does not work under Go 1.27+. The Makefile automatically falls back to `go1.26.11` if it is installed at `~/go/bin/go1.26.11`. Otherwise ensure an `entc` binary is on your `PATH`.

---

## Quick start

```bash
cd adapter-client

# Run the tutorial demo
make run

# Run all tests
make test

# Regenerate ent code from ent/schema/
make gen

# Build only
make build

# Tidy modules
make tidy

# Clean build artifacts and tutorial databases
make clean
```

### Expected output (`make run`)

```
=== Functional access (Responsibility → View) ===
alice can read account.view: true (expected: true)
bob can read account.view: false (expected: false)
alice can read admin.console: false (expected: false)
charlie can read account.view (no responsibility): false (expected: false)

=== Position-based row visibility ===
alice can see 1 account(s):
  - Acme Corp (A-001)
bob can see 1 account(s):
  - Globex (G-001)
charlie can see 2 account(s):
  - Acme Corp (A-001)
  - Globex (G-001)

=== Policy CRUD ===
alice can write opportunity.view: true (expected: true)
alice can write opportunity.view (after remove): false (expected: false)
bob can write account.view (via Support Rep): true (expected: true)
bob can read account.view (after filtered remove): false (expected: false)

=== Persistence ===
alice can read account.view (after reload): true (expected: true)

Tutorial complete.
```

---

## Key design decisions

### No Primary Position

Siebel's `Primary Position` was a denormalization hack to avoid recursive SQL joins. This tutorial intentionally omits it. Position membership is explicit and many-to-many (`User` ↔ `Position`). Visibility is computed at request time by walking the position tree in Go — no redundant columns, no consistency hazards.

### Two ent clients, one SQLite file

- **Application client** (`appClient`): manages `View`, `Position`, `User`, `Account`.
- **Adapter client** (created inside `entadapter.NewAdapter`): manages `CasbinRule` (the casbin policy storage table).

Both share the same SQLite database file (`tutorial.db`). The adapter creates the `casbin_rules` table automatically via `client.Schema.Create`.

### Auto-save

`e.EnableAutoSave(true)` means every `AddPolicy` / `RemovePolicy` / `AddGroupingPolicy` / etc. is persisted to the `CasbinRule` ent table immediately. Call `e.LoadPolicy()` to reload rules from storage (simulating an app restart).

### Views are placeholders

The `View` ent entity represents a UI screen/resource (e.g. `account.view`). In a real application these would be auto-generated from your schema later; for this tutorial they are first-class ent entities so policies can reference them by path.

---

## Extending

- **ent privacy:** Add an ent `Policy()` on `Account` that reads visible position IDs from `context.Context` and adds `OwnerPositionIDIn(...)` automatically, so row-level filtering is declarative and can't be forgotten at a call site.
- **ABAC attributes:** Register custom casbin functions (e.g. `hasTerritoryAccess`) and add them to the matcher in `rbac_model.conf` for more fine-grained record-level rules.
- **More positions:** Add more levels to the tree; `visibleAccounts` already handles arbitrary depth via recursion.

---

## License

MIT
