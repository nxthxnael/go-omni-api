package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// User holds the schema definition for the User entity.
type User struct {
	ent.Schema
}

// Fields of the User.
func (User) Fields() []ent.Field {
	return []ent.Field{
		// the id field that stores the unique identifier for each user
		// Default(uuid.New) performs auto generation
		// Unique() ensures no duplicates and also performs indexing for faster searches, hence increasing performance
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Unique(),

		// the first_name field that stores the  first name of a user
		// the NotEmpty() validation constraint ensures this field is not empty, while MaxLen() is self explanatory
		field.String("first_name").
			NotEmpty().
			MaxLen(100),

		// the last_name field holds the last name of a user
		field.String("last_name").
			NotEmpty().
			MaxLen(100),

		// the email field holds the email of the user
		field.String("email").
			NotEmpty().
			MaxLen(255).
			// Unique serves two purposes, one, it ensures no two users can register with the same email
			// and two, it creates an index automatically making "login by email" very fast
			Unique(),

		// the password field ensures security in the database
		field.String("password").
			NotEmpty().
			Sensitive(), // tells the framework to never include this field in JSON output or logs by default (it's and Ent-specific feature)

		// avatar field holds the url(cloudinary) to the user's profile image
		field.String("avatar").
			Optional(), // tells the db that this can be NULL

		// created at field holds the time when the user account was created
		field.Time("created_at").
			Default(time.Now). // sets the time automatically when created
			Immutable(),       // ensures that once created, it can't change

		// updated at holds the time at which any user details were updated
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),

		// deleted at nillable field allows for soft deletion of the user record
		field.Time("deleted_at").
			Optional().
			Nillable(), // apart from just being optional a nillable field ensures one must distinguish between an empty string "" and a database Null
	}
}

// Edges of the User.
func (User) Edges() []ent.Edge {
	return []ent.Edge{
		// edge case representing the one-to-many relationship between users and tasks
		edge.To("tasks", Task.Type),

		// edge case representing the one-to-many relationship between users and tags
		edge.To("tags", Tag.Type),
	}
}
