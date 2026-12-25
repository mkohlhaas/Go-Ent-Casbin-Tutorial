package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/casbin/casbin/v3"
	_ "github.com/mattn/go-sqlite3"

	"go-ent-casbin-tutorial/app-client/adapter"
	"go-ent-casbin-tutorial/app-client/ent"
	"go-ent-casbin-tutorial/app-client/ent/account"
	"go-ent-casbin-tutorial/app-client/ent/user"
)

func main() {
	ctx := context.Background()

	// Clean slate for the tutorial run.
	os.Remove("tutorial.db")

	dsn := "file:tutorial.db?_fk=1&_busy_timeout=5000"

	// -----------------------------------------------------------------------
	// 1. Single ent client for everything: domain entities AND casbin rules
	// -----------------------------------------------------------------------
	// Unlike adapter-client (which opens two clients), here we create one
	// ent client that owns View, Position, User, Account, AND CasbinRule.
	// The casbin-ent-adapter's CasbinRule schema is part of our ent schema,
	// so a single Schema.Create creates all tables at once.
	client, err := ent.Open("sqlite3", dsn)
	if err != nil {
		log.Fatalf("failed to open ent client: %v", err)
	}
	defer client.Close()

	if err := client.Schema.Create(ctx); err != nil {
		log.Fatalf("failed to create schema: %v", err)
	}

	// -----------------------------------------------------------------------
	// 2. Custom casbin adapter using the application's own ent client
	// -----------------------------------------------------------------------
	// Unlike adapter-client (which uses entadapter.NewAdapter and opens a
	// second client), here we wrap our existing client with a custom
	// casbin.Adapter implementation. One client, one connection pool,
	// one Schema.Create, one SQLite file.
	a := adapter.NewAdapter(client)

	// -----------------------------------------------------------------------
	// 3. Casbin enforcer
	// -----------------------------------------------------------------------
	e, err := casbin.NewEnforcer("rbac_model.conf", a)
	if err != nil {
		log.Fatalf("failed to create casbin enforcer: %v", err)
	}
	e.EnableAutoSave(true) // every Add/Remove policy is persisted immediately

	// -----------------------------------------------------------------------
	// 4. Seed views (UI screens/resources)
	// -----------------------------------------------------------------------
	accountView, err := client.View.Create().
		SetName("Account View").
		SetPath("account.view").
		SetDescription("View and edit customer accounts").
		Save(ctx)
	if err != nil {
		log.Fatalf("failed to create account view: %v", err)
	}

	opportunityView, err := client.View.Create().
		SetName("Opportunity View").
		SetPath("opportunity.view").
		SetDescription("View and edit sales opportunities").
		Save(ctx)
	if err != nil {
		log.Fatalf("failed to create opportunity view: %v", err)
	}

	adminView, err := client.View.Create().
		SetName("Admin Console").
		SetPath("admin.console").
		SetDescription("System administration").
		Save(ctx)
	if err != nil {
		log.Fatalf("failed to create admin view: %v", err)
	}

	// -----------------------------------------------------------------------
	// 5. Seed positions (hierarchy, no Primary Position)
	// -----------------------------------------------------------------------
	northRep, err := client.Position.Create().
		SetName("North Region Rep").
		Save(ctx)
	if err != nil {
		log.Fatalf("failed to create position: %v", err)
	}

	southRep, err := client.Position.Create().
		SetName("South Region Rep").
		Save(ctx)
	if err != nil {
		log.Fatalf("failed to create position: %v", err)
	}

	regionalMgr, err := client.Position.Create().
		SetName("Regional Manager").
		Save(ctx)
	if err != nil {
		log.Fatalf("failed to create position: %v", err)
	}

	// Regional Manager is the parent of both region reps.
	_, err = client.Position.UpdateOneID(regionalMgr.ID).
		AddChildren(northRep, southRep).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed to link position hierarchy: %v", err)
	}

	// -----------------------------------------------------------------------
	// 6. Seed users (each holds positions directly)
	// -----------------------------------------------------------------------
	alice, err := client.User.Create().
		SetLoginName("alice").
		SetDisplayName("Alice Smith").
		Save(ctx)
	if err != nil {
		log.Fatalf("failed to create user alice: %v", err)
	}
	bob, err := client.User.Create().
		SetLoginName("bob").
		SetDisplayName("Bob Jones").
		Save(ctx)
	if err != nil {
		log.Fatalf("failed to create user bob: %v", err)
	}

	// alice holds North Region Rep
	_, err = client.User.UpdateOneID(alice.ID).
		AddPositions(northRep).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed to assign position to alice: %v", err)
	}
	// bob holds South Region Rep
	_, err = client.User.UpdateOneID(bob.ID).
		AddPositions(southRep).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed to assign position to bob: %v", err)
	}

	// charlie holds Regional Manager (parent of both regions)
	charlie, err := client.User.Create().
		SetLoginName("charlie").
		SetDisplayName("Charlie Regional").
		Save(ctx)
	if err != nil {
		log.Fatalf("failed to create user charlie: %v", err)
	}
	_, err = client.User.UpdateOneID(charlie.ID).
		AddPositions(regionalMgr).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed to assign position to charlie: %v", err)
	}

	// -----------------------------------------------------------------------
	// 7. Seed accounts (records owned by a position)
	// -----------------------------------------------------------------------
	_, err = client.Account.Create().
		SetName("Acme Corp").
		SetAccountNumber("A-001").
		SetOwnerPosition(northRep).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed to create account: %v", err)
	}
	_, err = client.Account.Create().
		SetName("Globex").
		SetAccountNumber("G-001").
		SetOwnerPosition(southRep).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed to create account: %v", err)
	}

	// -----------------------------------------------------------------------
	// 8. Responsibility layer (casbin): which views can a responsibility see?
	// -----------------------------------------------------------------------
	if _, err := e.AddPolicy("Sales Manager", accountView.Path, "read"); err != nil {
		log.Fatalf("failed to add policy: %v", err)
	}
	if _, err := e.AddPolicy("Sales Manager", opportunityView.Path, "read"); err != nil {
		log.Fatalf("failed to add policy: %v", err)
	}

	// Assign users to responsibilities.
	if _, err := e.AddGroupingPolicy(alice.LoginName, "Sales Manager"); err != nil {
		log.Fatalf("failed to add grouping policy: %v", err)
	}

	// -----------------------------------------------------------------------
	// 9. Enforce functional access (can this user open this view?)
	// -----------------------------------------------------------------------
	fmt.Println("=== Functional access (Responsibility → View) ===")

	ok, err := e.Enforce(alice.LoginName, accountView.Path, "read")
	if err != nil {
		log.Fatalf("enforce error: %v", err)
	}
	fmt.Printf("alice can read account.view: %v (expected: true)\n", ok)

	ok, err = e.Enforce(bob.LoginName, accountView.Path, "read")
	if err != nil {
		log.Fatalf("enforce error: %v", err)
	}
	fmt.Printf("bob can read account.view: %v (expected: false)\n", ok)

	ok, err = e.Enforce(alice.LoginName, adminView.Path, "read")
	if err != nil {
		log.Fatalf("enforce error: %v", err)
	}
	fmt.Printf("alice can read admin.console: %v (expected: false)\n", ok)

	ok, err = e.Enforce(charlie.LoginName, accountView.Path, "read")
	if err != nil {
		log.Fatalf("enforce error: %v", err)
	}
	fmt.Printf("charlie can read account.view (no responsibility): %v (expected: false)\n", ok)

	// -----------------------------------------------------------------------
	// 10. Position layer (ent): which records can this user see in a view?
	// -----------------------------------------------------------------------
	fmt.Println("\n=== Position-based row visibility ===")

	aliceVisible, err := visibleAccounts(ctx, client, alice.ID)
	if err != nil {
		log.Fatalf("failed to get visible accounts: %v", err)
	}
	fmt.Printf("alice can see %d account(s):\n", len(aliceVisible))
	for _, acc := range aliceVisible {
		fmt.Printf("  - %s (%s)\n", acc.Name, acc.AccountNumber)
	}

	bobVisible, err := visibleAccounts(ctx, client, bob.ID)
	if err != nil {
		log.Fatalf("failed to get visible accounts: %v", err)
	}
	fmt.Printf("bob can see %d account(s):\n", len(bobVisible))
	for _, acc := range bobVisible {
		fmt.Printf("  - %s (%s)\n", acc.Name, acc.AccountNumber)
	}

	charlieVisible, err := visibleAccounts(ctx, client, charlie.ID)
	if err != nil {
		log.Fatalf("failed to get visible accounts: %v", err)
	}
	fmt.Printf("charlie can see %d account(s):\n", len(charlieVisible))
	for _, acc := range charlieVisible {
		fmt.Printf("  - %s (%s)\n", acc.Name, acc.AccountNumber)
	}

	// -----------------------------------------------------------------------
	// 11. Policy CRUD via casbin-ent-adapter
	// -----------------------------------------------------------------------
	fmt.Println("\n=== Policy CRUD ===")

	if _, err := e.AddPolicy("Sales Manager", opportunityView.Path, "write"); err != nil {
		log.Fatalf("failed to add write policy: %v", err)
	}
	ok, err = e.Enforce(alice.LoginName, opportunityView.Path, "write")
	if err != nil {
		log.Fatalf("enforce error: %v", err)
	}
	fmt.Printf("alice can write opportunity.view: %v (expected: true)\n", ok)

	if _, err := e.RemovePolicy("Sales Manager", opportunityView.Path, "write"); err != nil {
		log.Fatalf("failed to remove policy: %v", err)
	}
	ok, err = e.Enforce(alice.LoginName, opportunityView.Path, "write")
	if err != nil {
		log.Fatalf("enforce error: %v", err)
	}
	fmt.Printf("alice can write opportunity.view (after remove): %v (expected: false)\n", ok)

	if _, err := e.AddPolicies([][]string{
		{"Support Rep", accountView.Path, "read"},
		{"Support Rep", accountView.Path, "write"},
	}); err != nil {
		log.Fatalf("failed to add policies: %v", err)
	}
	if _, err := e.AddGroupingPolicy(bob.LoginName, "Support Rep"); err != nil {
		log.Fatalf("failed to add grouping policy: %v", err)
	}
	ok, err = e.Enforce(bob.LoginName, accountView.Path, "write")
	if err != nil {
		log.Fatalf("enforce error: %v", err)
	}
	fmt.Printf("bob can write account.view (via Support Rep): %v (expected: true)\n", ok)

	if _, err := e.RemoveFilteredPolicy(0, "Support Rep"); err != nil {
		log.Fatalf("failed to remove filtered policies: %v", err)
	}
	ok, err = e.Enforce(bob.LoginName, accountView.Path, "read")
	if err != nil {
		log.Fatalf("enforce error: %v", err)
	}
	fmt.Printf("bob can read account.view (after filtered remove): %v (expected: false)\n", ok)

	// -----------------------------------------------------------------------
	// 12. Persistence: reload policy from ent (simulates app restart)
	// -----------------------------------------------------------------------
	fmt.Println("\n=== Persistence ===")
	if err := e.LoadPolicy(); err != nil {
		log.Fatalf("failed to load policy: %v", err)
	}
	ok, err = e.Enforce(alice.LoginName, accountView.Path, "read")
	if err != nil {
		log.Fatalf("enforce error: %v", err)
	}
	fmt.Printf("alice can read account.view (after reload): %v (expected: true)\n", ok)

	fmt.Println("\nTutorial complete.")
}

// visibleAccounts returns all accounts visible to the user based on their
// position membership. A user can see accounts owned by any position they
// hold, or by any descendant of that position in the hierarchy.
func visibleAccounts(ctx context.Context, client *ent.Client, userID int) ([]*ent.Account, error) {
	userPositions, err := client.User.Query().
		Where(user.ID(userID)).
		QueryPositions().
		All(ctx)
	if err != nil {
		return nil, err
	}

	var visibleIDs []int
	var walk func(p *ent.Position)
	walk = func(p *ent.Position) {
		visibleIDs = append(visibleIDs, p.ID)
		children, err := p.QueryChildren().All(ctx)
		if err != nil {
			return
		}
		for _, child := range children {
			walk(child)
		}
	}

	for _, p := range userPositions {
		walk(p)
	}

	return client.Account.Query().
		Where(account.OwnerPositionIDIn(visibleIDs...)).
		All(ctx)
}
