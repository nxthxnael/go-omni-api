package schema

import (
	"regexp"
	"time"

	"entgo.io/ent"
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
	}
}

// Edges of the Tag.
func (Tag) Edges() []ent.Edge {
	return nil
}
