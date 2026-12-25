// Package schema defines the ent schema for the application domain.
//
// Account represents a business record (e.g., a customer account).
// Each account is owned by exactly one Position. Row-level visibility
// is determined by walking the position tree from the positions the
// current user holds.
package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// Account holds the schema definition for the Account entity.
type Account struct {
	ent.Schema
}

// Fields of the Account.
func (Account) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").NotEmpty(),
		field.String("account_number").NotEmpty().Unique(),
		field.Int("owner_position_id").Optional().Nillable(),
	}
}

// Edges of the Account.
func (Account) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("owner_position", Position.Type).
			Ref("accounts").
			Field("owner_position_id").
			Unique(),
	}
}
