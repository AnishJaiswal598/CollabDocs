package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

type Document struct {
    ent.Schema
}

func (Document) Fields() []ent.Field {
    return []ent.Field{
        field.String("id").Unique().NotEmpty(),
        field.String("owner_id").NotEmpty(),
        field.String("title").Default(""),
        field.Time("created_at").Default(time.Now),
        field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
    }
}

func (Document) Edges() []ent.Edge {
    return []ent.Edge{
        edge.To("events", DocumentEvent.Type),
        edge.To("owner", User.Type).
            Field("owner_id").
            Unique().
            Required(),
    }
}
