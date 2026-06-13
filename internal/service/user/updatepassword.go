/**
 * @Author: chentong
 * @Date: 2024/11/11 18:40
 */

package user

import (
	"errors"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	v1 "api-nav/api/v1"
	"api-nav/internal/dal/model"
	"api-nav/internal/middleware"
	"api-nav/pkg/security"
)

func (s *service) UpdatePassword(ctx *gin.Context, req *v1.UpdatePasswordReq) (*v1.UpdatePasswordResp, error) {
	user, err := s.userRepo.WithContext(ctx).
		FindOne(
			s.userRepo.WhereByID(ctx.GetInt(middleware.UserID)),
		)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.Join(errors.New("用户ID"), v1.ErrNotFound)
		}
		return nil, err
	}

	match, _ := security.VerifyPassword(user.Password, req.OldPassword)
	if !match {
		return nil, v1.ErrorUserOldPassword
	}
	if strings.TrimSpace(req.NewPassword) == "" {
		return nil, v1.ErrBadRequest
	}

	hashed, err := security.HashPassword(req.NewPassword)
	if err != nil {
		return nil, err
	}

	_, err = s.userRepo.WithContext(ctx).Update(&model.SysUser{Password: hashed}, s.userRepo.WhereByID(user.ID))
	if err != nil {
		return nil, err
	}

	return &v1.UpdatePasswordResp{}, nil
}
