package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/casbin/casbin/v3"
	entadapter "github.com/casbin/ent-adapter"
	_ "github.com/mattn/go-sqlite3"

	"go-ent-casbin-tutorial/adapter-client/ent"
	"go-ent-casbin-tutorial/adapter-client/ent/account"
	"go-ent-casbin-tutorial/adapter-client/ent/user"
)

func main() {
	ctx := context.Background()

	// Clean slate for the tutorial run.
	os.Remove("tutorial.db")

	dsn := "file:tutorial.db?_fk=1&_busy_timeout=5000"

	// -----------------------------------------------------------------------
	// 1. Ent client for application entities (View, Position, User, Account)
	// -----------------------------------------------------------------------
	appClient, err := ent.Open("sqlite3", dsn)
	if err != nil {
		log.Fatalf("failed to open ent client: %v", err)
	}
	defer appClient.Close()

	if err := appClient.Schema.Create(ctx); err != nil {
		log.Fatalf("failed to create application schema: %v", err)
	}

	// -----------------------------------------------------------------------
	// 2. Casbin ent adapter (owns the CasbinRule entity, same SQLite file)
	// -----------------------------------------------------------------------
	// Note: entadapter.NewAdapter opens its own ent client backed by the
	// same SQLite database. It creates the casbin_rules table internally.
	a, err := entadapter.NewAdapter("sqlite3", dsn)
	if err != nil {
		log.Fatalf("failed to create ent adapter: %v", err)
	}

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
	accountView, err := appClient.View.Create().
		SetName("Account View").
		SetPath("account.view").
		SetDescription("View and edit customer accounts").
		Save(ctx)
	if err != nil {
		log.Fatalf("failed to create account view: %v", err)
	}

	opportunityView, err := appClient.View.Create().
		SetName("Opportunity View").
		SetPath("opportunity.view").
		SetDescription("View and edit sales opportunities").
		Save(ctx)
	if err != nil {
		log.Fatalf("failed to create opportunity view: %v", err)
	}

	adminView, err := appClient.View.Create().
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
	northRep, err := appClient.Position.Create().
		SetName("North Region Rep").
		Save(ctx)
	if err != nil {
		log.Fatalf("failed to create position: %v", err)
	}

	southRep, err := appClient.Position.Create().
		SetName("South Region Rep").
		Save(ctx)
	if err != nil {
		log.Fatalf("failed to create position: %v", err)
	}

	regionalMgr, err := appClient.Position.Create().
		SetName("Regional Manager").
		Save(ctx)
	if err != nil {
		log.Fatalf("failed to create position: %v", err)
	}

	// Regional Manager is the parent of both region reps.
	_, err = appClient.Position.UpdateOneID(regionalMgr.ID).
		AddChildren(northRep, southRep).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed to link position hierarchy: %v", err)
	}

	// -----------------------------------------------------------------------
	// 6. Seed users (each holds positions directly)
	// -----------------------------------------------------------------------
	alice, err := appClient.User.Create().
		SetLoginName("alice").
		SetDisplayName("Alice Smith").
		Save(ctx)
	if err != nil {
		log.Fatalf("failed to create user alice: %v", err)
	}
	bob, err := appClient.User.Create().
		SetLoginName("bob").
		SetDisplayName("Bob Jones").
		Save(ctx)
	if err != nil {
		log.Fatalf("failed to create user bob: %v", err)
	}

	// alice holds North Region Rep
	_, err = appClient.User.UpdateOneID(alice.ID).
		AddPositions(northRep).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed to assign position to alice: %v", err)
	}
	// bob holds South Region Rep
	_, err = appClient.User.UpdateOneID(bob.ID).
		AddPositions(southRep).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed to assign position to bob: %v", err)
	}

	// charlie holds Regional Manager (parent of both regions)
	charlie, err := appClient.User.Create().
		SetLoginName("charlie").
		SetDisplayName("Charlie Regional").
		Save(ctx)
	if err != nil {
		log.Fatalf("failed to create user charlie: %v", err)
	}
	_, err = appClient.User.UpdateOneID(charlie.ID).
		AddPositions(regionalMgr).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed to assign position to charlie: %v", err)
	}

	// -----------------------------------------------------------------------
	// 7. Seed accounts (records owned by a position)
	// -----------------------------------------------------------------------
	_, err = appClient.Account.Create().
		SetName("Acme Corp").
		SetAccountNumber("A-001").
		SetOwnerPosition(northRep).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed to create account: %v", err)
	}
	_, err = appClient.Account.Create().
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
	// Sales Manager can read Account View and Opportunity View.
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

	aliceVisible, err := visibleAccounts(ctx, appClient, alice.ID)
	if err != nil {
		log.Fatalf("failed to get visible accounts: %v", err)
	}
	fmt.Printf("alice can see %d account(s):\n", len(aliceVisible))
	for _, acc := range aliceVisible {
		fmt.Printf("  - %s (%s)\n", acc.Name, acc.AccountNumber)
	}
	// Expected: only Acme Corp (owned by North Region Rep, which alice holds)

	bobVisible, err := visibleAccounts(ctx, appClient, bob.ID)
	if err != nil {
		log.Fatalf("failed to get visible accounts: %v", err)
	}
	fmt.Printf("bob can see %d account(s):\n", len(bobVisible))
	for _, acc := range bobVisible {
		fmt.Printf("  - %s (%s)\n", acc.Name, acc.AccountNumber)
	}
	// Expected: only Globex (owned by South Region Rep, which bob holds)

	charlieVisible, err := visibleAccounts(ctx, appClient, charlie.ID)
	if err != nil {
		log.Fatalf("failed to get visible accounts: %v", err)
	}
	fmt.Printf("charlie can see %d account(s):\n", len(charlieVisible))
	for _, acc := range charlieVisible {
		fmt.Printf("  - %s (%s)\n", acc.Name, acc.AccountNumber)
	}
	// Expected: both Acme Corp and Globex (Regional Manager is parent of both regions)

	// -----------------------------------------------------------------------
	// 11. Policy CRUD via casbin-ent-adapter
	// -----------------------------------------------------------------------
	fmt.Println("\n=== Policy CRUD ===")

	// Add a new policy: Sales Manager can write Opportunity View.
	if _, err := e.AddPolicy("Sales Manager", opportunityView.Path, "write"); err != nil {
		log.Fatalf("failed to add write policy: %v", err)
	}
	ok, err = e.Enforce(alice.LoginName, opportunityView.Path, "write")
	if err != nil {
		log.Fatalf("enforce error: %v", err)
	}
	fmt.Printf("alice can write opportunity.view: %v (expected: true)\n", ok)

	// Remove a policy: Sales Manager can no longer write Opportunity View.
	if _, err := e.RemovePolicy("Sales Manager", opportunityView.Path, "write"); err != nil {
		log.Fatalf("failed to remove policy: %v", err)
	}
	ok, err = e.Enforce(alice.LoginName, opportunityView.Path, "write")
	if err != nil {
		log.Fatalf("enforce error: %v", err)
	}
	fmt.Printf("alice can write opportunity.view (after remove): %v (expected: false)\n", ok)

	// Batch add policies.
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

	// RemoveFilteredPolicy: remove all policies where V0 == "Support Rep".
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
	// Load all positions the user directly holds.
	userPositions, err := client.User.Query().
		Where(user.ID(userID)).
		QueryPositions().
		All(ctx)
	if err != nil {
		return nil, err
	}

	// Collect all visible position IDs by walking down the position tree.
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

	// Query accounts owned by any visible position.
	return client.Account.Query().
		Where(account.OwnerPositionIDIn(visibleIDs...)).
		All(ctx)
}
