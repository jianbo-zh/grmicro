package service

import "context"

type adminerKey struct{}

type AdminAccess struct {
	ID            int
	Name          string
	IsSuper       bool
	ScenicAreaIDs []int
}

func NewAdminerContext(ctx context.Context, adm *AdminAccess) context.Context {
	return context.WithValue(ctx, adminerKey{}, adm)
}

func FromAdminerContext(ctx context.Context) (adm *AdminAccess, ok bool) {
	adm, ok = ctx.Value(adminerKey{}).(*AdminAccess)
	return
}
