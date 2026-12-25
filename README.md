# go-ent-casbin-tutorial

A step-by-step tutorial combining **ent** (v0.14.6), **casbin** (v3.8.1), and the **casbin-ent-adapter** (v1.4.0) to build a Siebel-inspired, position-based access control system — without the obsolete `Primary Position` denormalization.

Go 1.27 • SQLite

---

## Tutorial steps

| Step | Directory | Description |
|---|---|---|
| **1** | `adapter-client/` | Adapter owns its ent client (`entadapter.NewAdapter`). Two clients, one SQLite file. |
| **2** | `app-client/` | Application owns the ent client + custom `casbin.Adapter`. One client, one SQLite file. |

Start with **Step 1** to understand the core concepts, then compare with **Step 2** to see how to consolidate into a single ent client.

---

## Core concepts (shared by both steps)

### Two-layer access control

| Layer | Question | Technology |
|---|---|---|
| **Responsibility → View** | Can this user open this screen? | casbin `p`/`g` policies |
| **Position → Record** | Which records can this user see inside a view? | ent queries over a position hierarchy |

### Responsibility layer

A **Responsibility** is a functional permission bundle (e.g. "Sales Manager"). It grants access to **Views** (UI screens/resources such as `account.view`).

```
p, Sales Manager, account.view, read
g, alice, Sales Manager
```

`e.Enforce("alice", "account.view", "read")` → `true`

### Position layer (no Primary Position)

A **Position** is a node in the company hierarchy (tree). Users hold positions directly via a many-to-many edge — there is no denormalized `PrimaryPositionID` on `User`. Records (e.g. `Account`) are owned by exactly one `Position`. Visibility flows **downward**: if you hold a position, you can see records owned by that position or any of its descendants.

- Alice holds `North Region Rep` → sees `Acme Corp`
- Bob holds `South Region Rep` → sees `Globex`
- Charlie holds `Regional Manager` (parent of both regions) → sees both

---

## Quick start

```bash
# Step 1: adapter-client
cd adapter-client
make run
make test

# Step 2: app-client
cd app-client
make run
make test
```

From the root directory, you can also run both:

```bash
make run-a   # adapter-client demo
make run-b   # app-client demo
make test    # both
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

## Step details

### Step 1 — `adapter-client/`

Uses `entadapter.NewAdapter("sqlite3", dsn)` which opens its own ent client for the `CasbinRule` table. The application opens a separate client for `View`, `Position`, `User`, `Account`. Both share the same SQLite file.

See [`adapter-client/README.md`](adapter-client/README.md) for details.

### Step 2 — `app-client/`

The application creates one ent client with `CasbinRule` in its own schema. A custom `casbin.Adapter` (`adapter/casbin_adapter.go`) translates casbin calls into ent queries on `CasbinRule`. One client, one connection pool, one `Schema.Create`.

See [`app-client/README.md`](app-client/README.md) for details.

---

## Prerequisites

- Go 1.27
- For `make gen` (regenerating ent code): entc v0.14.6 does not work under Go 1.27+. The Makefiles fall back to `go1.26.11` if installed at `~/go/bin/go1.26.11`.

---

## License

MIT
