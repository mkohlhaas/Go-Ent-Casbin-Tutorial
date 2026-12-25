// Package schema defines the ent schema for the application domain.
//
// Position is a node in the company hierarchy. Positions form a tree
// (parent/children). A user can hold multiple positions. Visibility of
// records flows downward: if you hold a position, you can see records
// owned by that position or any of its descendants.
//
// There is no "Primary Position" — that denormalized Siebel artifact is
// intentionally omitted.
package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// Position holds the schema definition for the Position entity.
type Position struct {
	ent.Schema
}

// Fields of the Position.
func (Position) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").NotEmpty(),
		field.Int("parent_id").Optional().Nillable(),
	}
}

// Edges of the Position.
func (Position) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("children", Position.Type).
			From("parent").
			Unique().
			Field("parent_id"),
		edge.To("accounts", Account.Type),
		edge.From("users", User.Type).
			Ref("positions"),
	}
}
