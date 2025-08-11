package repo

import (
	"context"

	"grmicro/pkg/data/database"
	"grmicro/pkg/data/database/ent"
)

type IFile interface {
	CreateFile(context.Context, *ent.File) (*ent.File, error)
	GetFile(ctx context.Context, fileID int) (*ent.File, error)
	GetFiles(ctx context.Context, fileIDs []int) ([]*ent.File, error)
}

type File struct {
	db *database.Database
}

func NewFile(db *database.Database) IFile {
	return &File{db: db}
}

func (repo *File) CreateFile(ctx context.Context, file *ent.File) (*ent.File, error) {
	return repo.db.CreateFile(ctx, file)
}

func (repo *File) GetFile(ctx context.Context, fileID int) (*ent.File, error) {
	return repo.db.GetFileByID(ctx, fileID)
}

func (repo *File) GetFiles(ctx context.Context, fileIDs []int) ([]*ent.File, error) {
	return repo.db.GetFilesByIDs(ctx, fileIDs)
}
