package biz

import (
	"context"

	"grmicro/pkg/data/database/ent"
)

func (s *AdminBiz) GetScenicAreaModelCarIDs(ctx context.Context, scenicAreaIDs []int, modelId int, carIds []int) ([]int, error) {
	return s.repo.GetScenicAreaModelCarIDs(ctx, scenicAreaIDs, modelId, carIds)
}

func (s *AdminBiz) GetFile(ctx context.Context, fileID int) (*ent.File, error) {
	return s.repo.GetFile(ctx, fileID)
}

func (s *AdminBiz) GetCarVersions(ctx context.Context, scenicAreaId int, modelId int, carId int) ([]string, error) {
	return s.repo.GetCarVersions(ctx, scenicAreaId, modelId, carId)
}
