// Package schema defines the ent schema for the application domain.
//
// User represents an application user. A user holds many positions
// directly (many-to-many). There is no PrimaryPositionID — position
// membership is explicit and traversed at runtime.
package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// User holds the schema definition for the User entity.
type User struct {
	ent.Schema
}

// Fields of the User.
func (User) Fields() []ent.Field {
	return []ent.Field{
		field.String("login_name").NotEmpty().Unique(),
		field.String("display_name").Optional(),
	}
}

// Edges of the User.
func (User) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("positions", Position.Type),
	}
}
