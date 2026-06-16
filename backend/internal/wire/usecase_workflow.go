package wire

import (
	"context"
	"log"

	"cloudpsi-backend/internal/domain/entities"
	workflowdomain "cloudpsi-backend/internal/domain/workflow"
	ahpService "cloudpsi-backend/internal/usecase/adhocpurchase"
	assetService "cloudpsi-backend/internal/usecase/asset"
	orService "cloudpsi-backend/internal/usecase/orderrequest"
	shipService "cloudpsi-backend/internal/usecase/shipment"
	sdService "cloudpsi-backend/internal/usecase/stockdamage"
	stService "cloudpsi-backend/internal/usecase/storetransfer"
	wechatnotifyService "cloudpsi-backend/internal/usecase/wechatnotify"
	wfService "cloudpsi-backend/internal/usecase/workflow"
)

func bindWorkflowUsecases(
	workflow workflowdomain.Engine,
	shipment shipService.Contract,
	orderRequest orService.Contract,
	storeTransfer stService.Contract,
	stockDamage sdService.Contract,
	adHocPurchase ahpService.Contract,
	asset assetService.Contract,
	wechatNotify wechatnotifyService.Contract,
) {
	bindWorkflowCallbacks(workflow, orderRequest, storeTransfer, stockDamage, adHocPurchase, asset, wechatNotify)
	bindWorkflowConsumers(workflow, shipment, orderRequest, storeTransfer, stockDamage, adHocPurchase, asset)
	if srv, ok := workflow.(*wfService.Service); ok {
		srv.WithNotifier(wechatNotify)
	}
}

func bindWorkflowCallbacks(
	workflow workflowdomain.Engine,
	orderRequest orService.Contract,
	storeTransfer stService.Contract,
	stockDamage sdService.Contract,
	adHocPurchase ahpService.Contract,
	asset assetService.Contract,
	wechatNotify wechatnotifyService.Contract,
) {
	srv, ok := workflow.(*wfService.Service)
	if !ok {
		return
	}
	srv.WithCallbacks(
		func(ctx context.Context, inst *entities.WorkflowInstance, actorID string) error {
			switch inst.BizType {
			case "order_request":
				return orderRequest.HandleWorkflowApproved(ctx, inst.BizID, actorID)
			case "store_transfer":
				return storeTransfer.HandleWorkflowApproved(ctx, inst.BizID, actorID)
			case "stock_damage":
				return stockDamage.HandleWorkflowApproved(ctx, inst.BizID, actorID)
			case "ad_hoc_purchase":
				return adHocPurchase.HandleWorkflowApproved(ctx, inst.BizID, actorID)
			case "asset_claim", "asset_repair", "asset_scrap":
				return asset.HandleWorkflowApproved(ctx, inst.BizType, inst.BizID, actorID)
			default:
				return nil
			}
		},
		func(ctx context.Context, inst *entities.WorkflowInstance, actorID string) error {
			var err error
			switch inst.BizType {
			case "order_request":
				err = orderRequest.HandleWorkflowRejected(ctx, inst.BizID, actorID)
			case "store_transfer":
				err = storeTransfer.HandleWorkflowRejected(ctx, inst.BizID, actorID)
			case "stock_damage":
				err = stockDamage.HandleWorkflowRejected(ctx, inst.BizID, actorID)
			case "ad_hoc_purchase":
				err = adHocPurchase.HandleWorkflowRejected(ctx, inst.BizID, actorID)
			case "asset_claim", "asset_repair", "asset_scrap":
				err = asset.HandleWorkflowRejected(ctx, inst.BizType, inst.BizID, actorID)
			default:
				err = nil
			}
			if err != nil {
				return err
			}
			if wechatNotify != nil {
				if notifyErr := wechatNotify.NotifyDocumentRejected(ctx, inst, actorID); notifyErr != nil {
					log.Printf("wechat document rejected notification failed: instance=%s biz_type=%s biz_id=%s err=%v", inst.ID, inst.BizType, inst.BizID, notifyErr)
				}
			}
			return nil
		},
	)
}

func bindWorkflowConsumers(
	workflow workflowdomain.Engine,
	shipment shipService.Contract,
	orderRequest orService.Contract,
	storeTransfer stService.Contract,
	stockDamage sdService.Contract,
	adHocPurchase ahpService.Contract,
	asset assetService.Contract,
) {
	if srv, ok := orderRequest.(*orService.Service); ok {
		srv.WithWorkflowEngine(workflow)
		srv.WithShipmentService(shipment)
	}
	if srv, ok := storeTransfer.(*stService.Service); ok {
		srv.WithWorkflowEngine(workflow)
		srv.WithShipmentService(shipment)
	}
	if srv, ok := stockDamage.(*sdService.Service); ok {
		srv.WithWorkflowEngine(workflow)
	}
	if srv, ok := adHocPurchase.(*ahpService.Service); ok {
		srv.WithWorkflowEngine(workflow)
	}
	if srv, ok := asset.(*assetService.Service); ok {
		srv.WithWorkflowEngine(workflow)
	}
}
