package main

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"go-ent-casbin-tutorial/adapter-client/ent"
	"go-ent-casbin-tutorial/adapter-client/ent/user"
)

func newClient(t *testing.T, ctx context.Context) *ent.Client {
	t.Helper()
	os.Remove("test_tutorial.db")
	client, err := ent.Open("sqlite3", "file:test_tutorial.db?_fk=1&_busy_timeout=5000")
	require.NoError(t, err)
	require.NoError(t, client.Schema.Create(ctx))
	t.Cleanup(func() {
		client.Close()
		os.Remove("test_tutorial.db")
	})
	return client
}

func seedPositions(t *testing.T, ctx context.Context, client *ent.Client) (*ent.Position, *ent.Position, *ent.Position) {
	t.Helper()
	north, err := client.Position.Create().SetName("North Region Rep").Save(ctx)
	require.NoError(t, err)
	south, err := client.Position.Create().SetName("South Region Rep").Save(ctx)
	require.NoError(t, err)
	mgr, err := client.Position.Create().SetName("Regional Manager").Save(ctx)
	require.NoError(t, err)
	_, err = client.Position.UpdateOneID(mgr.ID).AddChildren(north, south).Save(ctx)
	require.NoError(t, err)
	return north, south, mgr
}

func seedUsers(t *testing.T, ctx context.Context, client *ent.Client, north, south *ent.Position) (*ent.User, *ent.User) {
	t.Helper()
	alice, err := client.User.Create().SetLoginName("alice").SetDisplayName("Alice Smith").Save(ctx)
	require.NoError(t, err)
	bob, err := client.User.Create().SetLoginName("bob").SetDisplayName("Bob Jones").Save(ctx)
	require.NoError(t, err)
	_, err = client.User.UpdateOneID(alice.ID).AddPositions(north).Save(ctx)
	require.NoError(t, err)
	if south != nil {
		_, err = client.User.UpdateOneID(bob.ID).AddPositions(south).Save(ctx)
		require.NoError(t, err)
	}
	return alice, bob
}

func seedAccounts(t *testing.T, ctx context.Context, client *ent.Client, north, south *ent.Position) (*ent.Account, *ent.Account) {
	t.Helper()
	acme, err := client.Account.Create().SetName("Acme Corp").SetAccountNumber("A-001").SetOwnerPosition(north).Save(ctx)
	require.NoError(t, err)
	globex, err := client.Account.Create().SetName("Globex").SetAccountNumber("G-001").SetOwnerPosition(south).Save(ctx)
	require.NoError(t, err)
	return acme, globex
}

func TestPositionBasedVisibility(t *testing.T) {
	ctx := context.Background()
	client := newClient(t, ctx)

	north, south, _ := seedPositions(t, ctx, client)
	alice, bob := seedUsers(t, ctx, client, north, south)
	_, _ = seedAccounts(t, ctx, client, north, south)

	// alice holds North Region Rep; mgr is parent of North and South.
	// alice should see accounts owned by North (and descendants, none).
	aliceVisible, err := visibleAccounts(ctx, client, alice.ID)
	require.NoError(t, err)
	require.Len(t, aliceVisible, 1)
	require.Equal(t, "Acme Corp", aliceVisible[0].Name)

	// bob holds South Region Rep.
	bobVisible, err := visibleAccounts(ctx, client, bob.ID)
	require.NoError(t, err)
	require.Len(t, bobVisible, 1)
	require.Equal(t, "Globex", bobVisible[0].Name)
}

func TestPositionTreeTraversal(t *testing.T) {
	ctx := context.Background()
	client := newClient(t, ctx)

	north, south, mgr := seedPositions(t, ctx, client)

	// A user holding Regional Manager sees both North and South accounts.
	regionalUser, err := client.User.Create().SetLoginName("regional").Save(ctx)
	require.NoError(t, err)
	_, err = client.User.UpdateOneID(regionalUser.ID).AddPositions(mgr).Save(ctx)
	require.NoError(t, err)

	acme, globex := seedAccounts(t, ctx, client, north, south)
	_ = acme
	_ = globex

	visible, err := visibleAccounts(ctx, client, regionalUser.ID)
	require.NoError(t, err)
	require.Len(t, visible, 2)
	names := []string{visible[0].Name, visible[1].Name}
	require.ElementsMatch(t, []string{"Acme Corp", "Globex"}, names)
}

func TestNoPrimaryPosition(t *testing.T) {
	ctx := context.Background()
	client := newClient(t, ctx)

	north, _, _ := seedPositions(t, ctx, client)
	alice, _ := seedUsers(t, ctx, client, north, nil)

	// alice holds North Region Rep directly; there is no PrimaryPositionID
	// field on User. Position membership is explicit and many-to-many.
	positions, err := client.User.Query().
		Where(user.ID(alice.ID)).
		QueryPositions().
		All(ctx)
	require.NoError(t, err)
	require.Len(t, positions, 1)
	require.Equal(t, "North Region Rep", positions[0].Name)
}

func TestAccountOwnerPosition(t *testing.T) {
	ctx := context.Background()
	client := newClient(t, ctx)

	north, _, _ := seedPositions(t, ctx, client)
	acme, err := client.Account.Create().
		SetName("Acme Corp").
		SetAccountNumber("A-001").
		SetOwnerPosition(north).
		Save(ctx)
	require.NoError(t, err)

	owner, err := acme.QueryOwnerPosition().Only(ctx)
	require.NoError(t, err)
	require.Equal(t, "North Region Rep", owner.Name)
}

func TestRegionalManagerSeesAllAccounts(t *testing.T) {
	ctx := context.Background()
	client := newClient(t, ctx)

	north, south, mgr := seedPositions(t, ctx, client)
	_, _ = seedAccounts(t, ctx, client, north, south)

	// charlie holds Regional Manager, parent of North and South
	charlie, err := client.User.Create().SetLoginName("charlie").Save(ctx)
	require.NoError(t, err)
	_, err = client.User.UpdateOneID(charlie.ID).AddPositions(mgr).Save(ctx)
	require.NoError(t, err)

	// Position-based visibility: charlie sees both accounts
	visible, err := visibleAccounts(ctx, client, charlie.ID)
	require.NoError(t, err)
	require.Len(t, visible, 2)
	names := []string{visible[0].Name, visible[1].Name}
	require.ElementsMatch(t, []string{"Acme Corp", "Globex"}, names)

	// Verify the many-to-many edge works both directions: Position -> Users
	users, err := mgr.QueryUsers().All(ctx)
	require.NoError(t, err)
	require.Len(t, users, 1)
	require.Equal(t, "charlie", users[0].LoginName)
}
