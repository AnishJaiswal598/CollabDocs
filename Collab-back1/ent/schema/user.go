package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

type User struct {
    ent.Schema
}

func (User) Fields() []ent.Field {
    return []ent.Field{
        field.String("id").Unique().DefaultFunc(func() string {
        return uuid.New().String()
    }),
        field.String("email").Unique().NotEmpty(),
        field.String("password_hash").Optional().MaxLen(1024),
        field.String("provider").Default("local").NotEmpty(),
        field.String("google_subject").Optional().Unique(),
        field.String("name").Optional(),
        field.Bool("email_verified").Default(false),
        field.Time("created_at").Default(time.Now),
        field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
    }
}

func (User) Edges() []ent.Edge {
    return []ent.Edge{
        edge.From("documents", Document.Type).Ref("owner"),
    }
}
