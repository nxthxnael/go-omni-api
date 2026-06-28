package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// Task holds the schema definition for the Task entity.
type Task struct {
	ent.Schema
}

// Fields of the Task.
func (Task) Fields() []ent.Field {
	return []ent.Field{
		// id field to store each tasks unique identifier
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New()).
			Unique(),

		// title field stores a task's heading/main idea
		field.String("title").
			NotEmpty().
			MaxLen(255),

		// description holds the elaboration of task details
		field.String("description").
			Optional().
			MaxLen(2000),

		// is completed holds the value for if a task has been done
		field.Bool("is_completed").
			Default(false),

		// deleted at nillable field allows for soft deletion of the user record, by storing a timestamp when deleted and nil when not
		field.Time("deleted_at").
			Optional().
			Nillable(),

		// created at holds he time the task was created
		field.Time("created_at").
			Default(time.Now()).
			Immutable(),

		// updated at holds the time a task was updated
		field.Time("updated_at").
			Default(time.Now()).
			UpdateDefault(time.Now()),
	}
}

// Edges of the Task.
func (Task) Edges() []ent.Edge {
	return []ent.Edge{
		// inverse edge representing a many-to-one relationship between tasks and their designated user/owner
		edge.From("owner", User.Type).
			Ref("tasks").
			Unique().   // ensures that each task can only have one owner
			Required(), // ensures that a task cannot be created without an owner

		// edge case representing a many-to-many relationship between tasks and tags
		edge.To("tag", Tag.Type),
	}
}
