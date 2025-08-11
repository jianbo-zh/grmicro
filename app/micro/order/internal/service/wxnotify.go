package service

import (
	"context"
	"encoding/json"
	"fmt"

	"grmicro/pkg/libs/errc"
	"grmicro/pkg/libs/wxutil"

	configV1 "grmicro/pkg/pb/config/v1"

	wxnotifyV1 "grmicro/pkg/pb/portal/wxnotify/v1"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/transport"
	"github.com/go-kratos/kratos/v2/transport/http"

	"grmicro/app/micro/order/internal/biz"
)

type WxNotifyService struct {
	appConf *configV1.App
	payConf *wxutil.PayConf
	biz     *biz.OrderBiz
	log     *log.Helper
}

func NewNotifyService(appConf *configV1.App, biz *biz.OrderBiz, logger log.Logger) *WxNotifyService {
	if appConf.Wxpay == nil {
		panic("config app.wxapp not found")
	}

	return &WxNotifyService{
		appConf: appConf,
		payConf: &wxutil.PayConf{
			MchId:                      appConf.Wxpay.MchId,
			MchCertificateSerialNumber: appConf.Wxpay.MchCertificateSerialNumber,
			MchApiv3Key:                appConf.Wxpay.MchApiv3Key,
			MchPrivateKeyPath:          appConf.Wxpay.MchPrivateKeyPath,
			MchPublicKeyId:             appConf.Wxpay.MchPublicKeyId,
			MchPublicKeyPath:           appConf.Wxpay.MchPublicKeyPath,
			AppId:                      appConf.Wxpay.AppId,
			AppSecret:                  appConf.Wxpay.AppSecret,
			NotifyUrl:                  appConf.Wxpay.NotifyUrl,
		},
		biz: biz,
		log: log.NewHelper(logger),
	}
}

func (s *WxNotifyService) WxNotify(ctx context.Context, req *wxnotifyV1.WxNotifyRequest) (*wxnotifyV1.WxNotifyReply, error) {
	tr, _ := transport.FromServerContext(ctx)
	t, ok := tr.(*http.Transport)
	if !ok {
		return nil, s.toSvcErr(ctx, fmt.Errorf("type assert failed"))
	}

	if req.Resource == nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("resource is nil"))
	}

	err := s.wxNotify(ctx, t.Request(), req.Resource.OriginalType)
	if err != nil {
		return nil, s.toSvcErr(ctx, fmt.Errorf("obiz.WxNotify error: %w", err))
	}

	return &wxnotifyV1.WxNotifyReply{
		Code:    "SUCCESS",
		Message: "",
	}, nil
}

// wxNotify
func (s *WxNotifyService) wxNotify(ctx context.Context, req *http.Request, originalType string) error {

	result, err := wxutil.ParseNotify(ctx, s.payConf, req)
	if err != nil {
		return fmt.Errorf("wxpay.ParseNotify error: %w", err)
	}

	bs, err := json.Marshal(result)
	if err != nil {
		return fmt.Errorf("json.Marshal error: %w", err)
	}
	fmt.Println("result: ", string(bs))

	switch originalType {
	case "transaction": // 支付回调
		err = s.handleWxNotifyOfPay(ctx, result)
		if err != nil {
			return fmt.Errorf("handle transaction notify error: %w", err)
		}
	case "refund": // 退款回调
		err = s.handleWxNotifyOfRefund(ctx, result)
		if err != nil {
			s.log.Errorf("handleWxNotifyOfRefund error: %w", err)
			return fmt.Errorf("handle refund notify error: %w", err)
		}
	default:
		return fmt.Errorf("unregister notify handler error: %w", err)
	}

	return nil
}

// handleWxNotifyOfPay
func (s *WxNotifyService) handleWxNotifyOfPay(ctx context.Context, req map[string]interface{}) error {

	bs, _ := json.Marshal(req)
	var payData wxutil.WxPayData
	err := json.Unmarshal(bs, &payData)
	if err != nil {
		return fmt.Errorf("json.Unmarshal error: %w", err)
	}

	if payData.TradeState != "SUCCESS" {
		// 非成功支付，不处理
		return nil
	}

	switch payData.Attach {
	case "deposit": // 订单押金(预付)
		if err = s.biz.PaidOrderDeposit(ctx, &payData); err != nil {
			return fmt.Errorf("biz.PaidOrderDeposit error: %w", err)
		}
	}

	return nil
}

// handleWxNotifyOfRefund
func (s *WxNotifyService) handleWxNotifyOfRefund(ctx context.Context, req map[string]interface{}) error {

	var data wxutil.WxRefundData

	bs, _ := json.Marshal(req)

	err := json.Unmarshal(bs, &data)
	if err != nil {
		return fmt.Errorf("json.Unmarshal error: %w", err)
	}

	err = s.biz.OrderRefunded(ctx, &data)
	if err != nil {
		return fmt.Errorf("biz.OrderRefunded error: %w", err)
	}

	return nil
}

func (s *WxNotifyService) toSvcErr(ctx context.Context, err error) error {
	s.log.Error(err.Error())
	return errc.ToHttpServiceError(err)
}
