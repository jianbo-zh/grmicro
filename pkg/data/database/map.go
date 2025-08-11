package database

import (
	"context"

	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/ent/scenicareamap"
)

func (m *Database) GetScenicAreaMap(ctx context.Context, scenicAreaID int) (*ent.ScenicAreaMap, error) {
	return m.MainDB().ScenicAreaMap.Query().
		Where(scenicareamap.ScenicAreaIDEQ(scenicAreaID)).
		First(ctx)
}
