package controllers

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"cloudpsi-backend/internal/interface/restful/dto/responses"
	biUC "cloudpsi-backend/internal/usecase/bi"
	"github.com/gin-gonic/gin"
)

const (
	biGroupByStore    = biUC.GroupByStore
	biGroupByRegion   = biUC.GroupByRegion
	biGroupByTime     = biUC.GroupByTime
	biGroupByProduct  = biUC.GroupByProduct
	biGroupByCategory = biUC.GroupByCategory
	biGroupBySupplier = biUC.GroupBySupplier
	biGroupByCustomer = biUC.GroupByCustomer

	biBucketDay   = biUC.BucketDay
	biBucketWeek  = biUC.BucketWeek
	biBucketMonth = biUC.BucketMonth
)

type biSeriesPoint = biUC.SeriesPoint
type biSeriesResponse = biUC.SeriesResponse

func (c *Controllers) GetBISales(ctx *gin.Context) {
	service, err := c.biServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	actor := actorScopeFromGin(ctx)
	params, err := parseBIQueryParams(ctx, true, []string{
		biGroupByStore,
		biGroupByRegion,
		biGroupByTime,
		biGroupByProduct,
		biGroupByCategory,
		biGroupByCustomer,
	})
	if err != nil {
		responses.BadRequest(ctx, err.Error(), "参数不合法")
		return
	}

	result, err := service.Sales(ctx.Request.Context(), actor, params)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, result)
}

func (c *Controllers) GetBIPurchase(ctx *gin.Context) {
	service, err := c.biServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	actor := actorScopeFromGin(ctx)
	params, err := parseBIQueryParams(ctx, true, []string{
		biGroupByStore,
		biGroupByRegion,
		biGroupByTime,
		biGroupByProduct,
		biGroupByCategory,
		biGroupBySupplier,
	})
	if err != nil {
		responses.BadRequest(ctx, err.Error(), "参数不合法")
		return
	}

	result, err := service.Purchase(ctx.Request.Context(), actor, params)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, result)
}

func (c *Controllers) GetBIInventory(ctx *gin.Context) {
	service, err := c.biServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	actor := actorScopeFromGin(ctx)
	params, err := parseBIQueryParams(ctx, false, []string{
		biGroupByStore,
		biGroupByRegion,
		biGroupByProduct,
		biGroupByCategory,
	})
	if err != nil {
		responses.BadRequest(ctx, err.Error(), "参数不合法")
		return
	}

	result, err := service.Inventory(ctx.Request.Context(), actor, params)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, result)
}

func parseBIQueryParams(ctx *gin.Context, allowBucket bool, supported []string) (biUC.QueryParams, error) {
	groupBy := strings.TrimSpace(ctx.Query("group_by"))
	if groupBy == "" {
		groupBy = biGroupByTime
	}
	if !containsString(supported, groupBy) {
		return biUC.QueryParams{}, fmt.Errorf("UNSUPPORTED_DIMENSION")
	}

	bucket := strings.TrimSpace(ctx.Query("bucket"))
	if allowBucket {
		if groupBy == biGroupByTime {
			if bucket == "" {
				bucket = biBucketDay
			}
			if bucket != biBucketDay && bucket != biBucketWeek && bucket != biBucketMonth {
				return biUC.QueryParams{}, fmt.Errorf("UNSUPPORTED_BUCKET")
			}
		} else {
			bucket = ""
		}
	}

	now := time.Now().UTC()
	from := parseTimeQuery(ctx.Query("from"))
	to := parseTimeQuery(ctx.Query("to"))
	if from.IsZero() {
		from = now.AddDate(0, 0, -30)
	}
	if to.IsZero() {
		to = now
	}
	from = from.UTC()
	to = to.UTC()
	if !to.After(from) {
		return biUC.QueryParams{}, fmt.Errorf("INVALID_TIME_RANGE")
	}

	return biUC.QueryParams{
		GroupBy: groupBy,
		Bucket:  bucket,
		From:    from,
		To:      to,
	}, nil
}

func parseTimeQuery(raw string) time.Time {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}
	}
	if ts, err := time.Parse(time.RFC3339, raw); err == nil {
		return ts
	}
	if ts, err := time.Parse("2006-01-02", raw); err == nil {
		return ts
	}
	return time.Time{}
}

func (c *Controllers) biServiceOrError() (biUC.Contract, error) {
	if c.biService == nil {
		return nil, errors.New("missing bi service")
	}
	return c.biService, nil
}

func containsString(items []string, target string) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}
