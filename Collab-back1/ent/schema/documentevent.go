package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

type DocumentEvent struct {
    ent.Schema
}

func (DocumentEvent) Fields() []ent.Field {
    return []ent.Field{
        field.String("document_id").NotEmpty(),
        field.Bytes("payload").Optional(),
        field.Time("created_at").Default(time.Now),
    }
}

func (DocumentEvent) Edges() []ent.Edge {
    return []ent.Edge{
        edge.From("document", Document.Type).Ref("events").Field("document_id").Required().Unique(),
    }
}
