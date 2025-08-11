package biz

import (
	"context"
	"fmt"
	"grmicro/app/portal/webadmin/internal/repo"

	"grmicro/pkg/data/database/ent"
	"grmicro/pkg/data/database/fieldstate"

	zzzV1 "grmicro/pkg/pb/zzz/v1"
)

func (s *AdminBiz) GetSshAccountList(ctx context.Context, req *repo.GetSshAccountList) (int, []*ent.SshAccount, error) {
	total, list, err := s.repo.GetSshAccountList(ctx, req)
	if err != nil {
		return 0, nil, fmt.Errorf("repo.GetSshAccountList error: %w", err)
	}

	for _, sa := range list {
		if sa.State == int(fieldstate.SshAccountState_Using) {
			car, err := s.repo.GetCar(ctx, *sa.CarID)
			if err != nil {
				return 0, nil, fmt.Errorf("repo.GetCar error: %w", err)
			}
			sa.CarName = car.CarName

			scenicArea, err := s.repo.GetScenicArea(ctx, car.ScenicAreaID)
			if err != nil {
				return 0, nil, fmt.Errorf("repo.GetScenicArea error: %w", err)
			}
			sa.ScenicAreaName = scenicArea.Name
		}
	}
	return total, list, nil
}

func (s *AdminBiz) CreateSshAccount(ctx context.Context, req *repo.CreateSshAccount) (*ent.SshAccount, error) {
	return s.repo.CreateSshAccount(ctx, req)
}

func (s *AdminBiz) UpdateSshAccount(ctx context.Context, req *repo.UpdateSshAccount) (*ent.SshAccount, error) {
	s.saKeyMutex.Lock(req.Id)
	defer s.saKeyMutex.Unlock(req.Id)

	return s.repo.UpdateSshAccount(ctx, req)
}

func (s *AdminBiz) DeleteSshAccount(ctx context.Context, id int) error {
	s.saKeyMutex.Lock(id)
	defer s.saKeyMutex.Unlock(id)

	sshAccount, err := s.repo.GetSshAccount(ctx, id)
	if err != nil {
		return fmt.Errorf("repo.GetSshAccount error: %w", err)
	}
	if sshAccount.State == int(fieldstate.SshAccountState_Using) {
		return fmt.Errorf("ssh account is using")
	}

	return s.repo.DeleteSshAccount(ctx, id)
}

func (s *AdminBiz) LoginSshAccount(ctx context.Context, id int, carId int) error {
	s.saKeyMutex.Lock(id)
	defer s.saKeyMutex.Unlock(id)

	sshAccount, err := s.repo.GetSshAccount(ctx, id)
	if err != nil {
		return fmt.Errorf("repo.GetSshAccount error: %w", err)

	} else if sshAccount.State != int(fieldstate.SshAccountState_Unuse) {
		return fmt.Errorf("ssh account is not unuse")
	}

	usingSshAccouts, err := s.repo.GetUsingSshAccounts(ctx)
	if err != nil {
		return fmt.Errorf("repo.GetUsingSshAccounts error: %w", err)
	}
	for _, sa := range usingSshAccouts {
		if sa.CarID != nil && *sa.CarID == carId {
			return fmt.Errorf("car is already logged in")
		}
	}

	car, err := s.repo.GetCar(ctx, carId)
	if err != nil {
		return fmt.Errorf("repo.GetCar error: %w", err)
	}

	_, err = s.grpcc.CarControlGrpc().AdminRemoteOperationLogin(ctx,
		&zzzV1.AdminRemoteOperationLoginRequest{
			DeviceId: car.DeviceID,
			Data: &zzzV1.AdminRemoteOperationLoginRequest_Data{
				VpnTool:  sshAccount.Type,
				User:     sshAccount.Username,
				Password: sshAccount.Password,
			},
		})
	if err != nil {
		return fmt.Errorf("carproxy.AdminRemoteOperationLogin error: %w", err)
	}

	err = s.repo.UpdateLoginSshAccount(ctx, id, car.ID, car.ScenicAreaID)
	if err != nil {
		return fmt.Errorf("repo.UpdateLoginSshAccount error: %w", err)
	}
	return nil
}

func (s *AdminBiz) LogoutSshAccount(ctx context.Context, id int) error {
	s.saKeyMutex.Lock(id)
	defer s.saKeyMutex.Unlock(id)

	sshAccount, err := s.repo.GetSshAccount(ctx, id)
	if err != nil {
		return fmt.Errorf("repo.GetSshAccount error: %w", err)
	}
	if sshAccount.State != int(fieldstate.SshAccountState_Using) {
		return fmt.Errorf("ssh account state not using")

	} else if sshAccount.CarID == nil {
		return fmt.Errorf("ssh account unbind car id")
	}

	car, err := s.repo.GetCar(ctx, *sshAccount.CarID)
	if err != nil {
		return fmt.Errorf("repo.GetCar error: %w", err)
	}

	err = s.repo.UpdateLogoutSshAccount(ctx, id, car.ID)
	if err != nil {
		return fmt.Errorf("repo.UpdateLogoutSshAccount error: %w", err)
	}

	_, err = s.grpcc.CarControlGrpc().AdminRemoteOperationLogout(ctx,
		&zzzV1.AdminRemoteOperationLogoutRequest{
			DeviceId: car.DeviceID,
			Data: &zzzV1.AdminRemoteOperationLogoutRequest_Data{
				VpnTool: sshAccount.Type,
			},
		})
	if err != nil {
		return fmt.Errorf("carproxy.AdminRemoteOperationLogout error: %w", err)
	}
	return nil
}
