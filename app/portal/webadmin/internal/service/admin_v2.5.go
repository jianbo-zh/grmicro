package service

import (
	"context"
	"fmt"
	"grmicro/app/portal/webadmin/internal/biz"
	"grmicro/app/portal/webadmin/internal/repo"
	"math"
	"sort"
	"strings"
	"time"

	zzzV1 "grmicro/pkg/pb/zzz/v1"

	v1 "grmicro/pkg/pb/portal/webadmin/v1"

	"google.golang.org/protobuf/types/known/timestamppb"

	"grmicro/pkg/data/database/fieldtype"

	"grmicro/pkg/libs/errc"
	"grmicro/pkg/libs/util"
	"grmicro/pkg/libs/util/setime"
)

// CarAlarmLevelRank24 车辆告警级别列表
func (s *AdminService) CarAlarmLevelRank24(ctx context.Context, req *v1.CarAlarmLevelRank24Request) (*v1.CarAlarmLevelRank24Reply, error) {
	if req.CarId <= 0 {
		return nil, errc.NewError(errc.CodeParamErr, "param `car_id` error")
	}

	if err := s.validRangeType(req.RangeType); err != nil {
		return nil, err
	}

	var (
		stime time.Time
		etime time.Time
		err   error
	)

	switch req.RangeType.GetType() {
	case v1.DateRange_None:
		stime, etime = STIME, time.Now()
	case v1.DateRange_Year:
		stime, etime = setime.GetSETimeCurrentYear()
	case v1.DateRange_Month:
		stime, etime = setime.GetSETimeCurrentMonth()
	case v1.DateRange_Week:
		stime, etime = setime.GetSETimeCurrentWeek()
	case v1.DateRange_Day:
		stime, etime = setime.GetSETimeCurrentDay()
	case v1.DateRange_Custom:
		stime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomStartDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomStartDate error: %w", err)
		}
		etime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomEndDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomEndDate error: %w", err)
		}
		etime = etime.AddDate(0, 0, 1)
	default:
		return nil, fmt.Errorf("param type error")
	}

	results, err := s.biz.GetCarAlarmLevelRank(ctx, int(req.CarId), stime, etime)
	if err != nil {
		return nil, fmt.Errorf("biz.GetCarAlarmList error: %w", err)
	}

	// 排序
	sort.Slice(results, func(i, j int) bool { return results[i].Level > results[j].Level })

	var list []*v1.CarAlarmLevelRank24Reply_Data
	for _, val := range results {
		//0-信息 1-告警 2-错误 3-故障
		levelName := ""
		switch val.Level {
		case 0:
			levelName = "信息"
		case 1:
			levelName = "告警"
		case 2:
			levelName = "错误"
		case 3:
			levelName = "故障"

		}
		list = append(list, &v1.CarAlarmLevelRank24Reply_Data{
			Name:  levelName,
			Count: int32(val.Count),
		})
	}

	return &v1.CarAlarmLevelRank24Reply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    list,
	}, nil
}

// CarAlarmModuleRank24 车辆告警模块列表
func (s *AdminService) CarAlarmModuleRank24(ctx context.Context, req *v1.CarAlarmModuleRank24Request) (*v1.CarAlarmModuleRank24Reply, error) {
	if req.CarId <= 0 {
		return nil, errc.NewError(errc.CodeParamErr, "param `car_id` error")
	}

	if err := s.validRangeType(req.RangeType); err != nil {
		return nil, err
	}

	var (
		stime time.Time
		etime time.Time
		err   error
	)

	switch req.RangeType.GetType() {
	case v1.DateRange_None:
		stime, etime = STIME, time.Now()
	case v1.DateRange_Year:
		stime, etime = setime.GetSETimeCurrentYear()
	case v1.DateRange_Month:
		stime, etime = setime.GetSETimeCurrentMonth()
	case v1.DateRange_Week:
		stime, etime = setime.GetSETimeCurrentWeek()
	case v1.DateRange_Day:
		stime, etime = setime.GetSETimeCurrentDay()
	case v1.DateRange_Custom:
		stime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomStartDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomStartDate error: %w", err)
		}
		etime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomEndDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomEndDate error: %w", err)
		}
		etime = etime.AddDate(0, 0, 1)
	default:
		return nil, fmt.Errorf("param type error")
	}

	results, err := s.biz.GetCarAlarmModuleRank(ctx, int(req.CarId), stime, etime)
	if err != nil {
		return nil, fmt.Errorf("biz.GetCarAlarmList error: %w", err)
	}

	// 排序
	sort.Slice(results, func(i, j int) bool { return results[i].Count > results[j].Count })

	var list []*v1.CarAlarmModuleRank24Reply_Data
	for i, val := range results {
		if i >= 5 {
			break
		}

		list = append(list, &v1.CarAlarmModuleRank24Reply_Data{
			Name:  val.ModuleName,
			Count: int32(val.Count),
		})
	}

	return &v1.CarAlarmModuleRank24Reply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    list,
	}, nil
}

// CarAlarmIDRank24 车辆告警ID列表
func (s *AdminService) CarAlarmIDRank24(ctx context.Context, req *v1.CarAlarmIDRank24Request) (*v1.CarAlarmIDRank24Reply, error) {
	if req.CarId <= 0 {
		return nil, errc.NewError(errc.CodeParamErr, "param `car_id` error")
	}

	if err := s.validRangeType(req.RangeType); err != nil {
		return nil, err
	}

	var (
		stime time.Time
		etime time.Time
		err   error
	)

	switch req.RangeType.GetType() {
	case v1.DateRange_None:
		stime, etime = STIME, time.Now()
	case v1.DateRange_Year:
		stime, etime = setime.GetSETimeCurrentYear()
	case v1.DateRange_Month:
		stime, etime = setime.GetSETimeCurrentMonth()
	case v1.DateRange_Week:
		stime, etime = setime.GetSETimeCurrentWeek()
	case v1.DateRange_Day:
		stime, etime = setime.GetSETimeCurrentDay()
	case v1.DateRange_Custom:
		stime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomStartDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomStartDate error: %w", err)
		}
		etime, err = time.ParseInLocation(time.DateOnly, req.RangeType.GetCustomEndDate(), time.Local)
		if err != nil {
			return nil, fmt.Errorf("param CustomEndDate error: %w", err)
		}
		etime = etime.AddDate(0, 0, 1)
	default:
		return nil, fmt.Errorf("param type error")
	}

	results, err := s.biz.GetCarAlarmIDRank(ctx, int(req.CarId), stime, etime)
	if err != nil {
		return nil, fmt.Errorf("biz.GetCarAlarmList error: %w", err)
	}

	// 排序
	sort.Slice(results, func(i, j int) bool { return results[i].Count > results[j].Count })

	var list []*v1.CarAlarmIDRank24Reply_Data
	for i, val := range results {
		if i >= 5 {
			break
		}

		list = append(list, &v1.CarAlarmIDRank24Reply_Data{
			Id:    int32(val.AlarmID),
			Name:  val.Desc,
			Count: int32(val.Count),
		})
	}

	return &v1.CarAlarmIDRank24Reply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    list,
	}, nil
}

// SetUserCls25 设置用户分类
func (s *AdminService) SetUserCls25(ctx context.Context, req *v1.SetUserCls25Request) (*v1.SetUserCls25Reply, error) {
	if req.ScenicAreaId <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param scenicAreaId must > 0"))
	}
	scenicAreaID, err := s.validateAdminScenicAreaID(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("validateAdminScenicAreaID error: %w", err))
	}

	switch fieldtype.UserCls(req.UserCls) {
	case fieldtype.UserCls_Normal, fieldtype.UserCls_Tester:
	default:
		return nil, s.toSvcErr(ctx, fmt.Errorf("param `userCls` value error"))
	}

	err = s.biz.SetUserCls(ctx, scenicAreaID, int(req.UserId), fieldtype.UserCls(req.UserCls))
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.SetUserCls error: %w", err))
	}

	return &v1.SetUserCls25Reply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

func (s *AdminService) GetCarModules(ctx context.Context, req *v1.GetCarModulesRequest) (*v1.GetCarModulesReply, error) {
	modules := []string{
		"alarm", "control", "communication", "external_command", "guardian", "planning", "sys_monitor", "state_machine",
		"worker", "canbus", "localization", "perception", "prediction", "pnc_bag", "candump",
	}

	return &v1.GetCarModulesReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    modules,
	}, nil
}

func (s *AdminService) GetCarLogs(ctx context.Context, req *v1.GetCarLogsRequest) (*v1.GetCarLogsReply, error) {
	if req.CarId <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param `car_id` error"))
	}

	car, err := s.biz.GetCar(ctx, int(req.CarId))
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCar error: %w", err))
	}

	_, err = s.validateAdminScenicAreaID(ctx, int(car.ScenicAreaID))
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("validateAdminScenicAreaID error: %w", err))
	}

	adm, ok := FromAdminerContext(ctx)
	if !ok {
		return nil, s.toSvcErr(ctx, fmt.Errorf("from adminer context error"))
	}

	var (
		moduleNames []string
		stime       *timestamppb.Timestamp
		etime       *timestamppb.Timestamp
	)

	if req.ModuleName != "" {
		moduleNames = append(moduleNames, req.ModuleName)
	}
	if req.StartTime > 0 {
		stime = &timestamppb.Timestamp{Seconds: req.StartTime}
	} else {
		stime = &timestamppb.Timestamp{Seconds: time.Now().Unix() - 7776000}
	}
	if req.EndTime > 0 {
		etime = &timestamppb.Timestamp{Seconds: req.EndTime}
	} else {
		etime = &timestamppb.Timestamp{Seconds: time.Now().Unix()}
	}

	var carlogs []*v1.CarLog
	ctxg := s.operatorContext(ctx, adm.ID)
	reply, err := s.grpcc.CarControlGrpc().AdminQueryLogBagFiles(ctxg,
		&zzzV1.AdminQueryLogBagFilesRequest{
			DeviceId: car.DeviceID,
			Data: &zzzV1.AdminQueryLogBagFilesRequest_Data{
				ModuleNames: moduleNames,
				StartTime:   stime,
				EndTime:     etime,
			},
		})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("carproxy.AdminQueryLogBagFiles error: %w", err))

	} else if reply.Data == nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("carproxy.AdminQueryLogBagFiles reply.Data is nil"))
	}

	for _, module := range reply.Data.ModuleFiles {
		if module.Files == nil {
			continue
		}
		for _, file := range module.Files {
			carlogs = append(carlogs, &v1.CarLog{
				CarId:      int32(car.ID),
				CarName:    car.CarName,
				ModuleName: module.ModuleName,
				FileName:   file.FileName,
				FileSize:   util.FormatFileSize(file.FileSizeBytes),
				CreateTime: formatTime(time.Unix(file.CreateTime.Seconds, 0), 0),
			})
		}
	}

	if len(carlogs) > 0 {
		sort.Slice(carlogs, func(i, j int) bool {
			return carlogs[i].CreateTime > carlogs[j].CreateTime
		})
	}

	return &v1.GetCarLogsReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
		Data:    carlogs,
	}, nil
}

func (s *AdminService) AddCarLogUploadQueue(ctx context.Context, req *v1.AddCarLogUploadQueueRequest) (*v1.AddCarLogUploadQueueReply, error) {
	if req.CarId <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param `car_id` error"))
	}
	if len(req.FileName) == 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param `file_names` is empty"))
	}

	car, err := s.biz.GetCar(ctx, int(req.CarId))
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCar error: %w", err))
	}

	_, err = s.validateAdminScenicAreaID(ctx, int(car.ScenicAreaID))
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("validateAdminScenicAreaID error: %w", err))
	}

	adm, ok := FromAdminerContext(ctx)
	if !ok {
		return nil, s.toSvcErr(ctx, fmt.Errorf("from adminer context error"))
	}

	if s.appConf == nil || s.appConf.UploadLogFtp == nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("config app.log_upload_ftp is nil"))
	}

	var fileNames []string
	for _, fileName := range req.FileName {
		if fileName == "" {
			return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param `file_names` contains empty string"))
		}
		fileNames = append(fileNames, strings.TrimSpace(fileName))
	}

	uuid := time.Now().UnixMilli()
	ctxg := s.operatorContext(ctx, adm.ID)
	reply, err := s.grpcc.CarControlGrpc().AdminPackUploadFiles(ctxg,
		&zzzV1.AdminUploadLogBagFilesRequest{
			DeviceId: car.DeviceID,
			Data: &zzzV1.AdminUploadLogBagFilesRequest_Data{
				TaskId:    uint64(uuid),
				FileNames: fileNames,
				Auth: &zzzV1.AdminUploadLogBagFilesRequest_Data_Auth{
					Host:     s.appConf.UploadLogFtp.Host,
					Port:     s.appConf.UploadLogFtp.Port,
					Username: s.appConf.UploadLogFtp.Username,
					Password: s.appConf.UploadLogFtp.Password,
				},
			},
		})
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("carproxy.AdminPackUploadFiles error: %w", err))
	} else if reply.Data == nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("carproxy.AdminPackUploadFiles reply.Data is nil"))
	} else if reply.Data.DlName == "" {
		return nil, s.toSvcErr(ctx, fmt.Errorf("carproxy.AdminPackUploadFiles reply.Data.DlName is empty"))
	}

	downloadUrl := fmt.Sprintf("%s/%s", strings.TrimRight(s.appConf.DownloadLogUrl, "/"), strings.TrimLeft(reply.Data.DlName, "/"))

	// 记录上传队列
	_, err = s.biz.AddCarLogUploadQueue(ctx, int(car.ID), car.DeviceID, uuid, downloadUrl)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.AddCarLogUploadQueue error: %w", err))
	}

	return &v1.AddCarLogUploadQueueReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

func (s *AdminService) GetCarLogUploadQueue(ctx context.Context, req *v1.GetCarLogUploadQueueRequest) (*v1.GetCarLogUploadQueueReply, error) {
	if req.CarId <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param `car_id` error"))
	}

	car, err := s.biz.GetCar(ctx, int(req.CarId))
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCar error: %w", err))
	}

	_, err = s.validateAdminScenicAreaID(ctx, int(car.ScenicAreaID))
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("validateAdminScenicAreaID error: %w", err))
	}

	if req.PageNo <= 0 {
		req.PageNo = 1
	}

	if req.PageSize <= 0 || req.PageSize > biz.PAGE_SIZE_MAX {
		req.PageSize = biz.PAGE_SIZE
	}

	offset := (req.PageNo - 1) * req.PageSize

	total, results, err := s.biz.GetCarLogUploadList(ctx, int(req.CarId), int(offset), int(req.PageSize))
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("biz.GetCarLogUploadList error: %w", err))
	}

	var list []*v1.LogQueueTask
	for _, val := range results {
		list = append(list, &v1.LogQueueTask{
			Id:            int32(val.ID),
			Uuid:          int64(val.UUID),
			CarId:         int32(val.CarID),
			UploadState:   val.UploadState,
			UploadProcess: int32(val.UploadProcess),
			DownloadUrl:   val.DownloadURL,
			CreateTime:    formatTime(val.CreateTime, 0),
			UpdateTime:    formatTime(val.UpdateTime, 0),
		})
	}

	return &v1.GetCarLogUploadQueueReply{
		Code:       SuccessCode,
		Message:    SuccessOperate,
		Data:       list,
		PageNo:     req.PageNo,
		PageSize:   req.PageSize,
		TotalPage:  int32(math.Ceil(float64(total) / float64(req.PageSize))),
		TotalCount: int32(total),
	}, nil
}

func (s *AdminService) GetOrderRefundList(ctx context.Context, req *v1.GetOrderRefundListRequest) (*v1.GetOrderRefundListReply, error) {

	scenicAreaIDs, err := s.getAdminScenicAreaIDs(ctx, int(req.ScenicAreaId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "getAdminScenicAreaIDs error: %w", err)
	}

	if req.PageNo <= 0 {
		req.PageNo = 1
	}

	if req.PageSize <= 0 || req.PageSize > biz.PAGE_SIZE_MAX {
		req.PageSize = biz.PAGE_SIZE
	}

	offset := (req.PageNo - 1) * req.PageSize

	total, refunds, err := s.biz.GetOrderRefundList(ctx, &repo.GetOrderRefundListReq{
		ScenicAreaIds: scenicAreaIDs,
		Type:          int(req.Type),
		State:         int(req.State),
		OrderNo:       req.OrderNo,
		Offset:        int(offset),
		Limit:         int(req.PageSize),
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.GetOrderRefundList error: %w", err)
	}

	scenicAreaMap := make(map[int]string)
	initiatorMap := make(map[int]string)
	initiatorMap[0] = ""

	var list []*v1.OrderRefund
	for _, refund := range refunds {
		if _, exists := scenicAreaMap[refund.ScenicAreaID]; !exists {
			scenicArea, err := s.biz.GetScenicArea(ctx, refund.ScenicAreaID)
			if err != nil {
				return nil, s.toSvcErrf(ctx, "biz.GetScenicArea error: %w", err)
			}
			scenicAreaMap[refund.ScenicAreaID] = scenicArea.Name
		}

		if _, exists := initiatorMap[refund.InitiatorID]; !exists {
			operationUser, err := s.biz.GetOperationUser(ctx, refund.InitiatorID)
			if err != nil {
				return nil, s.toSvcErrf(ctx, "biz.GetOperationUser error: %w", err)
			}
			initiatorMap[refund.InitiatorID] = operationUser.Username
		}

		finishTime := ""
		if refund.FinishTime != nil {
			finishTime = formatTime(*refund.FinishTime, 0)
		}
		list = append(list, &v1.OrderRefund{
			Id:             int32(refund.ID),
			Type:           int32(refund.Type),
			ScenicAreaId:   int32(refund.ScenicAreaID),
			ScenicAreaName: scenicAreaMap[refund.ScenicAreaID],
			InitiatorId:    int32(refund.InitiatorID),
			InitiatorName:  initiatorMap[refund.InitiatorID],
			OrderId:        int32(refund.OrderID),
			OrderNo:        refund.OrderNo,
			RefundNo:       refund.RefundNo,
			WxRefundId:     refund.WxRefundID,
			RefundAmount:   float32(refund.RefundAmount) / 100,
			State:          int32(refund.State),
			Remark:         refund.Remark,
			Errmsg:         refund.Errmsg,
			FinishTime:     finishTime,
			CreateTime:     formatTime(refund.CreateTime, 0),
		})
	}

	return &v1.GetOrderRefundListReply{
		Code:       SuccessCode,
		Message:    SuccessOperate,
		Data:       list,
		PageSize:   req.PageSize,
		PageNo:     req.PageNo,
		TotalPage:  int32(math.Ceil(float64(total) / float64(req.PageSize))),
		TotalCount: int32(total),
	}, nil
}

func (s *AdminService) SshAccountList(ctx context.Context, req *v1.SshAccountListRequest) (*v1.SshAccountListReply, error) {
	if req.PageNo <= 0 {
		req.PageNo = 1
	}

	if req.PageSize <= 0 || req.PageSize > biz.PAGE_SIZE_MAX {
		req.PageSize = biz.PAGE_SIZE
	}

	offset := (req.PageNo - 1) * req.PageSize

	total, sshAccounts, err := s.biz.GetSshAccountList(ctx, &repo.GetSshAccountList{
		Username: req.Username,
		Type:     req.Type,
		State:    req.State,
		Offset:   int(offset),
		Limit:    int(req.PageSize),
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.GetSshAccountList error: %w", err)
	}

	var list []*v1.SshAccount
	for _, account := range sshAccounts {
		scenicAreaId := 0
		if account.ScenicAreaID != nil {
			scenicAreaId = *account.ScenicAreaID
		}
		carId := 0
		if account.CarID != nil {
			carId = *account.CarID
		}
		list = append(list, &v1.SshAccount{
			Id:             int32(account.ID),
			Type:           account.Type,
			Username:       account.Username,
			Password:       account.Password,
			ScenicAreaId:   int32(scenicAreaId),
			ScenicAreaName: account.ScenicAreaName,
			CarId:          int32(carId),
			CarName:        account.CarName,
			State:          int32(account.State),
			UseTime:        util.FormatTime(account.UseTime, 0),
			CreateTime:     util.FormatTime(account.CreateTime, 0),
			UpdateTime:     util.FormatTime(account.UpdateTime, 0),
		})
	}

	return &v1.SshAccountListReply{
		Code:       SuccessCode,
		Message:    SuccessOperate,
		Data:       list,
		PageSize:   req.PageSize,
		PageNo:     req.PageNo,
		TotalPage:  int32(math.Ceil(float64(total) / float64(req.PageSize))),
		TotalCount: int32(total),
	}, nil
}

func (s *AdminService) AddSshAccount(ctx context.Context, req *v1.AddSshAccountRequest) (*v1.AddSshAccountReply, error) {
	if !util.InSlice(req.Type, []string{"pgyvisitor"}) {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param type error"))
	}
	if req.Username == "" || req.Password == "" {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param username or password error"))
	}
	_, err := s.biz.CreateSshAccount(ctx, &repo.CreateSshAccount{
		Type:     req.Type,
		Username: req.Username,
		Password: req.Password,
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.CreateSshAccount error: %w", err)
	}
	return &v1.AddSshAccountReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

func (s *AdminService) UpdateSshAccount(ctx context.Context, req *v1.UpdateSshAccountRequest) (*v1.UpdateSshAccountReply, error) {
	if req.Id <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param id error"))
	}
	if !util.InSlice(req.Type, []string{"pgyvisitor"}) {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param type error"))
	}
	if req.Username == "" || req.Password == "" {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param username or password error"))
	}

	_, err := s.biz.UpdateSshAccount(ctx, &repo.UpdateSshAccount{
		Id:       int(req.Id),
		Type:     req.Type,
		Username: req.Username,
		Password: req.Password,
	})
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.UpdateSshAccount error: %w", err)
	}
	return &v1.UpdateSshAccountReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

func (s *AdminService) DeleteSshAccount(ctx context.Context, req *v1.DeleteSshAccountRequest) (*v1.DeleteSshAccountReply, error) {
	if req.Id <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param id error"))
	}
	err := s.biz.DeleteSshAccount(ctx, int(req.Id))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.DeleteSshAccount error: %w", err)
	}
	return &v1.DeleteSshAccountReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

func (s *AdminService) LoginSshAccount(ctx context.Context, req *v1.LoginSshAccountRequest) (*v1.LoginSshAccountReply, error) {
	if req.Id <= 0 || req.CarId <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param id or carId error"))
	}
	adm, ok := FromAdminerContext(ctx)
	if !ok {
		return nil, s.toSvcErrf(ctx, "from adminer context error")
	}

	err := s.biz.LoginSshAccount(s.operatorContext(ctx, adm.ID), int(req.Id), int(req.CarId))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.LoginSshAccount error: %w", err)
	}
	return &v1.LoginSshAccountReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}

func (s *AdminService) LogoutSshAccount(ctx context.Context, req *v1.LogoutSshAccountRequest) (*v1.LogoutSshAccountReply, error) {
	if req.Id <= 0 {
		return nil, s.toSvcErr(ctx, errc.NewError(errc.CodeParamErr, "param id error"))
	}
	adm, ok := FromAdminerContext(ctx)
	if !ok {
		return nil, s.toSvcErrf(ctx, "from adminer context error")
	}

	err := s.biz.LogoutSshAccount(s.operatorContext(ctx, adm.ID), int(req.Id))
	if err != nil {
		return nil, s.toSvcErrf(ctx, "biz.LogoutSshAccount error: %w", err)
	}
	return &v1.LogoutSshAccountReply{
		Code:    SuccessCode,
		Message: SuccessOperate,
	}, nil
}
