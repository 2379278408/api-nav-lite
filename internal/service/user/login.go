/**
 * @Author: chentong
 * @Date: 2024/05/26 上午12:27
 */

package user

import (
	"context"
	"errors"
	"time"

	v1 "api-nav/api/v1"
	"api-nav/internal/dal/model"
	"api-nav/pkg/security"
	"gorm.io/gorm"
)

func (s *service) Login(ctx context.Context, req *v1.LoginReq) (resp *v1.LoginResp, err error) {
	user, err := s.userRepo.WithContext(ctx).
		FindOne(
			s.userRepo.WhereByUsername(req.Username),
		)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, v1.ErrorUserNameAndPassword
		}
		return nil, v1.ErrorUserNameAndPassword
	}

	match, needsUpgrade := security.VerifyPassword(user.Password, req.Password)
	if !match {
		return nil, v1.ErrorUserNameAndPassword
	}
	if needsUpgrade {
		hashed, hashErr := security.HashPassword(req.Password)
		if hashErr != nil {
			return nil, v1.ErrorTokenGeneration
		}
		_, err = s.userRepo.WithContext(ctx).Update(&model.SysUser{Password: hashed}, s.userRepo.WhereByID(user.ID))
		if err != nil {
			return nil, err
		}
	}

	token, err := s.Jwt.GenToken(user.ID, user.Role, time.Now().Add(time.Hour*24))
	if err != nil {
		return nil, v1.ErrorTokenGeneration
	}

	return &v1.LoginResp{Token: token}, nil
}
