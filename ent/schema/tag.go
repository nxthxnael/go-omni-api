package schema

import (
	"regexp"
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// Tag holds the schema definition for the Tag entity.
type Tag struct {
	ent.Schema
}

// Fields of the Tag.
func (Tag) Fields() []ent.Field {
	return []ent.Field{
		// id holds unique identifier for a tag
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New()).
			Unique(),

		// name holds the tag name
		field.String("name").
			NotEmpty().
			MaxLen(50),

		// color holds the hashed color value, e.g. #fff, #ffffff, e.t.c.
		field.String("colour").
			Match(regexp.MustCompile(`^#(?:[0-9a-fA-F]{3}|[0-9a-fA]{6})$`)).
			Optional(),

		// created at holds the time when a tag was created
		field.Time("created_at").
			Default(time.Now()),

		// updated at holds the time at which a tag was updated
		field.Time("updated_at").
			Default(time.Now()).
			UpdateDefault(time.Now()),

		// deleted at nillable field allows for soft deletion of the user record, by storing a timestamp when deleted and nil when not
		field.Time("deleted_at").
			Optional().
			Nillable(),
	}
}

// Edges of the Tag.
func (Tag) Edges() []ent.Edge {
	return []ent.Edge{
		// inverse edge representing a many-to-one relationship, where each task belongs to one user
		edge.From("owner", User.Type).
			Ref("tags").
			Unique().
			Required(),

		// inverse edge representing a many-to-many relationship between tags and tasks
		edge.From("tasks", Task.Type).
			Ref("tags"),
	}
}
