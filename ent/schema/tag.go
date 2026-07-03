package schema

import (
	"regexp"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// Tag holds the schema definition for the Tag entity.
type Tag struct {
	ent.Schema
}

func (Tag) Mixin() []ent.Mixin {
	return []ent.Mixin{
		AuditMixin{},
	}
}

// Fields of the Tag.
func (Tag) Fields() []ent.Field {
	return []ent.Field{
		// id holds unique identifier for a tag
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Unique(),

		// name holds the tag name
		field.String("name").
			NotEmpty().
			MaxLen(50),

		// color holds the hashed color value, e.g. #fff, #ffffff, e.t.c.
		field.String("colour").
			Match(regexp.MustCompile(`^#(?:[0-9a-fA-F]{3}|[0-9a-fA]{6})$`)).
			Optional(),

		// created_at, updated_at and deleted_at are represented in the AuditMixin
	}
}

// Edges of the Tag.
func (Tag) Edges() []ent.Edge {
	return []ent.Edge{
		// inverse edge representing a many-to-one relationship, where each task belongs to one user
		edge.From("owner", User.Type).
			Ref("tag").
			Unique().
			Required(),

		// inverse edge representing a many-to-many relationship between tags and tasks
		edge.From("task", Task.Type).
			Ref("tag"),
	}
}
