package domain

import (
	"context"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type viewAsCenterKey struct{}

// WithViewAsCenterID marca que la petición corresponde a la vista "ver como
// centro" del superadmin y fija el único centro sobre el que puede operar.
func WithViewAsCenterID(ctx context.Context, id primitive.ObjectID) context.Context {
	return context.WithValue(ctx, viewAsCenterKey{}, id)
}

// ViewAsCenterID devuelve el centro fijado por SuperAdminViewAs, si existe.
func ViewAsCenterID(ctx context.Context) (primitive.ObjectID, bool) {
	id, ok := ctx.Value(viewAsCenterKey{}).(primitive.ObjectID)
	return id, ok
}
