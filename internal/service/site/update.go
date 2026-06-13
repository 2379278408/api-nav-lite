/**
 * @Author: chentong
 * @Date: 2024/06/30 下午10:14
 */

package site

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	v1 "api-nav/api/v1"
	"api-nav/internal/dal/model"
	"api-nav/internal/dal/query"
	"api-nav/internal/dal/repository"
	"api-nav/pkg/gormx"
	"api-nav/pkg/tools"
)

const (
	FaviconWidth  = 64
	FaviconHeight = 64
)

func (s *service) Update(ctx *gin.Context, req *v1.SiteUpdateReq) (resp *v1.SiteUpdateResp, err error) {
	update := make(map[string]any)

	if req.CategoryId != 0 {
		column := gormx.ColumnName(query.StSite.CategoryID)
		update[column] = req.CategoryId
	}
	if req.Title != "" {
		column := gormx.ColumnName(query.StSite.Title)
		update[column] = req.Title
	}
	if req.Icon != "" {
		base64Str, err := tools.ResizeURLImgToBase64(req.Icon, FaviconWidth, FaviconHeight)
		if err != nil {
			base64Str = repository.DefaultFaviconBase64
		}

		column := gormx.ColumnName(query.StSite.Icon)
		update[column] = base64Str
	}
	if req.File != nil && req.File.Size > 0 {
		base64Str, err := tools.ResizeMultipartImgToBase64(req.File, FaviconWidth, FaviconHeight)
		if err != nil {
			base64Str = repository.DefaultFaviconBase64
		}

		column := gormx.ColumnName(query.StSite.Icon)
		update[column] = base64Str
	}
	if req.Description != "" {
		column := gormx.ColumnName(query.StSite.Description)
		update[column] = req.Description
	}
	if req.Url != "" {
		column := gormx.ColumnName(query.StSite.URL)
		update[column] = req.Url
	}
	if req.IsUsed != nil {
		column := gormx.ColumnName(query.StSite.IsUsed)
		update[column] = req.IsUsed
	}
	if req.Sort != nil && *req.Sort >= 0 {
		column := gormx.ColumnName(query.StSite.Sort)
		update[column] = *req.Sort
	}

	tagIDs := parsePositiveIDsCSV(req.TagIDs)
	modelIDs := parsePositiveIDsCSV(req.ModelIDs)
	paymentMethodIDs := parsePositiveIDsCSV(req.PaymentMethodIDs)

	db := query.StSite.WithContext(ctx.Request.Context()).UnderlyingDB()
	err = db.Transaction(func(tx *gorm.DB) error {
		freshTx := func() *gorm.DB {
			return tx.Session(&gorm.Session{NewDB: true})
		}

		if len(update) > 0 {
			if err := freshTx().Model(&model.StSite{}).Where("id = ?", req.Id).Updates(update).Error; err != nil {
				return err
			}
		}

		if req.TagIDs != nil {
			if err := freshTx().Model(&model.StSiteTag{}).Where("site_id = ?", req.Id).Delete(&model.StSiteTag{}).Error; err != nil {
				return err
			}
			for _, tagID := range tagIDs {
				if err := freshTx().Create(&model.StSiteTag{SiteID: req.Id, TagID: tagID}).Error; err != nil {
					return err
				}
			}
		}

		if req.ModelIDs != nil {
			jsonData, err := json.Marshal(modelIDs)
			if err != nil {
				return err
			}
			if err := freshTx().Model(&model.StSite{}).Where("id = ?", req.Id).Update("supported_models", string(jsonData)).Error; err != nil {
				return err
			}
		}

		if req.PaymentMethodIDs != nil {
			if err := freshTx().Model(&model.StSitePayment{}).Where("site_id = ?", req.Id).Delete(&model.StSitePayment{}).Error; err != nil {
				return err
			}
			for _, paymentMethodID := range paymentMethodIDs {
				if err := freshTx().Create(&model.StSitePayment{SiteID: req.Id, PaymentMethodID: paymentMethodID}).Error; err != nil {
					return err
				}
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return &v1.SiteUpdateResp{ID: req.Id}, nil
}

func parsePositiveIDsCSV(raw *string) []int {
	if raw == nil {
		return nil
	}
	ids := make([]int, 0)
	for _, idStr := range strings.Split(*raw, ",") {
		id, _ := strconv.Atoi(strings.TrimSpace(idStr))
		if id > 0 {
			ids = append(ids, id)
		}
	}
	return ids
}
