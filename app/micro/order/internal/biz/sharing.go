package biz

import (
	"context"
	"fmt"
	"grmicro/app/micro/order/internal/repo"
	"time"

	"grmicro/pkg/data/database/fieldstate"

	"grmicro/pkg/libs/typec"
	"grmicro/pkg/libs/wxutil"

	zzzV1 "grmicro/pkg/pb/zzz/v1"

	"github.com/wechatpay-apiv3/wechatpay-go/services/profitsharing"
)

// OrderProfitSharing 发起分润
func (biz *OrderBiz) ExecuteOrderSharing(ctx context.Context, operator *zzzV1.Operator, sharingID int) error {
	orderSharing, err := biz.repo.GetOrderSharing(ctx, sharingID)
	if err != nil {
		return fmt.Errorf("repo.GetOrderSharing error: %w", err)

	} else if orderSharing.State == fieldstate.OrderSharingState_Shared {
		return nil

	} else if orderSharing.SharingAmount <= 0 {
		return nil
	}

	order, err := biz.repo.GetOrder(ctx, orderSharing.OrderID)
	if err != nil {
		return fmt.Errorf("repo.GetOrder error: %w", err)
	}

	// 可能存在多次退款，所以不直接用orderSharing的金额
	profitAmount := order.DepositAmount - order.RefundedAmount
	if profitAmount <= 0 {
		// 更新分润完成
		_, err = biz.repo.UpdateOrderSharingCanceled(ctx, sharingID, 0)
		if err != nil {
			return fmt.Errorf("repo.UpdateOrderSharingCanceled error: %w", err)
		}
		return nil
	}

	var ors []wxutil.OrderReceiver
	for _, recv := range orderSharing.Receivers {
		if recv.SharingRatio <= 0 || (recv.Type != 1 && recv.Type != 2) {
			continue
		}

		sharingAmount := int64(float64(profitAmount) * recv.SharingRatio / 100)
		if sharingAmount <= 0 {
			continue
		}

		typ := wxutil.OrderReceiverType_MerchantID
		if recv.Type == 2 {
			typ = wxutil.OrderReceiverType_PersonalOpenID
		}

		ors = append(ors, wxutil.OrderReceiver{
			Type:        typ,
			Account:     recv.Account,
			Name:        recv.Name,
			Amount:      sharingAmount,
			Description: "分账",
		})
	}

	if len(ors) > 0 {
		if _, err = wxutil.ProfitSharing(ctx, biz.payConf, &wxutil.ProfitSharingRequest{
			SubMchid:        order.MchID,
			TransactionId:   order.WxTxID,
			SharingNo:       orderSharing.SharingNo,
			UnfreezeUnsplit: true,
			Receivers:       ors,
		}); err != nil {
			fmt.Println("err: ", err)
			return fmt.Errorf("wxpayBiz.ProfitSharing error: %w", err)
		}

	} else {
		if _, err = wxutil.UnfreezeProfitSharing(ctx, biz.payConf, &wxutil.UnfreezeProfitSharingRequest{
			TransactionId: order.WxTxID,
			SubMchid:      order.MchID,
			SharingNo:     orderSharing.SharingNo,
			Description:   "解冻全部剩余资金",
		}); err != nil {
			return fmt.Errorf("wxpayBiz.UnfreezeProfitSharing error: %w", err)
		}
	}

	_, err = biz.repo.UpdateOrderSharingInitiated(ctx, sharingID, profitAmount)
	if err != nil {
		return fmt.Errorf("repo.UpdateOrderSharingInitiated error: %w", err)
	}

	taskTime := time.Now().Add(typec.TaskTimeout_OrderProfitSharingResult)
	if err = biz.repo.AddOrderProfitSharingResultTask(ctx, taskTime, orderSharing.ID); err != nil {
		return fmt.Errorf("repo.AddOrderProfitSharingResultTask error: %w", err)
	}

	return nil
}

// OrderProfitSharingResult 查询订单分润结果
func (biz *OrderBiz) CheckOrderSharingResult(ctx context.Context, operator *zzzV1.Operator, sharingID int) error {
	orderSharing, err := biz.repo.GetOrderSharing(ctx, sharingID)
	if err != nil {
		return fmt.Errorf("repo.GetOrderSharing error: %w", err)

	} else if orderSharing.State == fieldstate.OrderSharingState_Shared {
		return nil
	}

	order, err := biz.repo.GetOrder(ctx, orderSharing.OrderID)
	if err != nil {
		return fmt.Errorf("repo.GetOrder error: %w", err)
	}

	res, err := wxutil.QueryProfitSharing(ctx, biz.payConf, &wxutil.QueryProfitSharingRequest{
		TransactionId: order.WxTxID,
		SubMchid:      order.MchID,
		SharingNo:     orderSharing.SharingNo,
	})
	if err != nil {
		return fmt.Errorf("wxpayBiz.QueryProfitSharing error: %w", err)
	}

	if *res.State != profitsharing.ORDERSTATUS_FINISHED {
		return fmt.Errorf("OrderProfitSharing processing")
	}

	// 开启事务
	repoTx, err := biz.repo.Tx(ctx)
	if err != nil {
		return fmt.Errorf("repo.Tx error: %w", err)
	}

	var txerr error
	defer func() {
		// 检查是否需要事务回滚
		if err := recover(); err != nil {
			biz.log.Errorf("recover error: %w", err)
			repoTx.Rollback()

		} else if txerr != nil {
			repoTx.Rollback()
		}
	}()

	for _, recv := range res.Receivers {
		_, txerr = biz.repo.AddOrderSharingBill(ctx, &repo.AddOrderSharingBill{
			TxID:           order.WxTxID,
			OrderID:        order.ID,
			OrderNo:        order.OrderNo,
			ScenicAreaID:   order.ScenicAreaID,
			ScenicAreaName: order.ScenicAreaName,
			TxAccount:      *recv.Account,
			TxAccountName:  "",
			TxAmount:       *recv.Amount,
			Remark:         *recv.Description + " " + string(*recv.Result),
			TxTime:         *recv.FinishTime,
		})
		if txerr != nil {
			return fmt.Errorf("repo.AddOrderSharingBill error: %w", txerr)
		}
	}

	// 更新分润完成
	if _, txerr = biz.repo.UpdateOrderShared(ctx, sharingID); txerr != nil {
		return fmt.Errorf("repo.UpdateOrderShared error: %w", txerr)
	}

	// 提交事务
	if txerr = repoTx.Commit(); txerr != nil {
		return fmt.Errorf("repoTx.Commit error: %w", txerr)
	}

	return nil
}
