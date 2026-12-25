// Package schema defines the ent schema for the application domain.
//
// A "View" represents a UI screen or resource that a user can access.
// Responsibilities (casbin policies) grant access to views;
// Positions determine which records inside a view are visible.
package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

// View holds the schema definition for the View entity.
type View struct {
	ent.Schema
}

// Fields of the View.
func (View) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").NotEmpty(),
		field.String("path").NotEmpty().Unique(),
		field.String("description").Optional(),
	}
}

// Edges of the View.
func (View) Edges() []ent.Edge {
	return nil
}
