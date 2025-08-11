package database

import (
	"context"

	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/ent/profitreceiver"
	"grmicro/pkg/data/database/fieldstate"
)

func (m *Database) GetEnableProfitReceivers(ctx context.Context, scenicAreaID int) ([]*ent.ProfitReceiver, error) {
	return m.MainDB().ProfitReceiver.Query().
		Where(profitreceiver.ScenicAreaIDEQ(scenicAreaID)).
		Where(profitreceiver.StateEQ(int(fieldstate.ProfitState_Enable))).
		All(ctx)
}
