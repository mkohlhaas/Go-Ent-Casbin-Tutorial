# app-client — Step 2: Application owns the ent client

A complete, runnable tutorial showing how to combine **ent** (v0.14.6), **casbin** (v3.8.1), and a **custom casbin.Adapter** to build a Siebel-inspired, position-based access control system — without the obsolete `Primary Position` denormalization.

Go 1.27 • SQLite

This is **Step 2** of the tutorial. Unlike Step 1 (`adapter-client/`), where the `casbin-ent-adapter` opens and manages its own ent client, here the **application creates the ent client** and a custom `casbin.Adapter` wraps it. The application's ent schema includes `CasbinRule` alongside `View`, `Position`, `User`, and `Account`.

See the [root README](../README.md) for the full tutorial overview and a comparison with Step 1.

---

## Architecture

Same two layers as Step 1, but with a single ent client:

| Layer | Question | Technology |
|---|---|---|
| **Responsibility → View** | Can this user open this screen? | casbin `p`/`g` policies via custom `casbin.Adapter` |
| **Position → Record** | Which records can this user see inside a view? | ent queries over a position hierarchy |

### Custom casbin.Adapter

The adapter in `adapter/casbin_adapter.go` implements `casbin.Adapter` by translating casbin calls (`AddPolicy`, `RemovePolicy`, `LoadPolicy`, `SavePolicy`, etc.) into ent queries on the `CasbinRule` entity. Because it uses the application's own `*ent.Client`, there is:

- **One connection pool** (not two)
- **One `Schema.Create`** (creates `casbin_rules` + domain tables together)
- **One SQLite file** (`tutorial.db`)

### Position layer (ent, no Primary Position)

Same as Step 1: a tree of `Position` nodes, users hold positions via many-to-many, records are owned by positions, visibility flows downward.

---

## Project layout

```
app-client/
├── go.mod / go.sum
├── main.go                  # runnable tutorial demo
├── rbac_model.conf          # casbin model definition (RBAC)
├── hybrid_test.go           # tests for visibility, tree traversal, no Primary Position
├── Makefile                 # gen/build/run/test/tidy/clean
├── adapter/
│   └── casbin_adapter.go    # custom casbin.Adapter wrapping the ent client
├── ent/
│   ├── generate.go          # go generate entrypoint
│   ├── schema/
│   │   ├── casbinrule.go    # casbin policy storage (Ptype, V0..V5)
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
cd app-client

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

## Step 1 vs Step 2

| Aspect | Step 1 (`adapter-client/`) | Step 2 (`app-client/`) |
|---|---|---|
| ent client owner | casbin-ent-adapter (`NewAdapter`) | Application (`ent.Open`) |
| Adapter type | `entadapter.Adapter` | Custom `adapter.Adapter` |
| `CasbinRule` schema | Owned by adapter package | In application's `ent/schema/` |
| Connection pools | Two (one per client) | One (shared) |
| `Schema.Create` calls | Two (one per client) | One (all tables at once) |

---

## Key design decisions

### No Primary Position

Siebel's `Primary Position` was a denormalization hack to avoid recursive SQL joins. This tutorial intentionally omits it. Position membership is explicit and many-to-many (`User` ↔ `Position`). Visibility is computed at request time by walking the position tree in Go — no redundant columns, no consistency hazards.

### Custom vs built-in adapter

Step 1 uses `entadapter.NewAdapter()`, which is convenient but opens a second ent client. Step 2 shows how to write your own `casbin.Adapter` when you want a single client managing both domain data and casbin policies.

### Auto-save

Both steps call `e.EnableAutoSave(true)`, so every `AddPolicy` / `RemovePolicy` / `AddGroupingPolicy` / etc. is persisted immediately. Call `e.LoadPolicy()` to reload rules from storage (simulating an app restart).

### Views are placeholders

The `View` ent entity represents a UI screen/resource (e.g. `account.view`). In a real application these would be auto-generated from your schema later.

---

## Extending

- **ent privacy:** Add an ent `Policy()` on `Account` that reads visible position IDs from `context.Context` and adds `OwnerPositionIDIn(...)` automatically.
- **ABAC attributes:** Register custom casbin functions and add them to the matcher in `rbac_model.conf`.
- **More positions:** Add more levels to the tree; `visibleAccounts` handles arbitrary depth via recursion.

---

## License

MIT
