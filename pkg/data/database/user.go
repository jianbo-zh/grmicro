package database

import (
	"context"

	"grmicro/pkg/data/database/ent"
)

func (db *Database) GetUser(ctx context.Context, id int) (*ent.User, error) {
	return db.MainDB().User.Get(ctx, id)
}
