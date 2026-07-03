package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/mixin"
)

type AuditMixin struct {
	mixin.Schema
}

func (AuditMixin) Fields() []ent.Field {
	return []ent.Field{
		// deleted_at stores a nil/timestamp(when deleted) value
		field.Time("deleted_at").
			Optional().
			Nillable(), // apart from just being optional a nillable field ensures one must distinguish between an empty string "" and a database Null

		// created_at stores the time at which a record was created
		field.Time("created_at").
			Default(time.Now). // sets the time automatically when created
			Immutable(),       // ensures that once created, it can't change

		// updated_at holds the time at which a record received changes
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}
