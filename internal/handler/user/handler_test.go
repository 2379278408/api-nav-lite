/**
 * @Author: chentong
 * @Date: 2025/02/08 22:05
 */

package user

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	httpexpect "github.com/gavv/httpexpect/v2"
	"github.com/gin-gonic/gin"
	"go.uber.org/mock/gomock"

	v1 "api-nav/api/v1"
	"api-nav/internal/handler"
	"api-nav/internal/middleware"
	userservice "api-nav/internal/service/user"
	"api-nav/pkg/config"
	"api-nav/pkg/jwt"
	"api-nav/pkg/log"
)

var userId = 1

var logger *log.Logger

var hdl *handler.Handler

var j *jwt.JWT

var router *gin.Engine

var trustedProxyCIDRs = []string{"127.0.0.1/32", "::1/128", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16"}

func performFormRequest(r http.Handler, method, path string, form url.Values, remoteAddr string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewBufferString(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded; charset=UTF-8")
	req.RemoteAddr = remoteAddr
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)
	return resp
}

func genToken(t *testing.T) string {
	token, err := j.GenToken(userId, "admin", time.Now().Add(time.Hour*24))
	if err != nil {
		t.Error(err)
		return token
	}
	return token
}

func newHttpExcept(t *testing.T, router *gin.Engine) *httpexpect.Expect {
	return httpexpect.WithConfig(httpexpect.Config{
		Client: &http.Client{
			Transport: httpexpect.NewBinder(router),
			Jar:       httpexpect.NewCookieJar(),
		},
		Reporter: httpexpect.NewAssertReporter(t),
		Printers: nil,
	})
}

func TestMain(m *testing.M) {
	fmt.Println("begin")
	err := os.Setenv("APP_CONF", "../../../config/test.yml")
	if err != nil {
		fmt.Println("Setenv error", err)
	}

	envConf := flag.String("conf", "config/test.yml", "config path, eg: -conf ./config/test.yml")
	flag.Parse()
	conf := config.NewConfig(*envConf)

	// modify log directory
	logPath := filepath.Join("../../../", conf.GetString("log.log_file_name"))
	conf.Set("log.log_file_name", logPath)

	logger = log.NewLog(conf)

	hdl = handler.NewHandler(logger)

	j = jwt.NewJwt(conf)

	gin.SetMode(gin.TestMode)
	router = gin.Default()
	router.Use(
		middleware.CORSMiddleware(),
		middleware.ResponseLogMiddleware(logger),
		middleware.RequestLogMiddleware(logger),
	)

	code := m.Run()
	fmt.Println("test end")

	os.Exit(code)
}

func TestUserHandler_Logout(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserService := userservice.NewMockService(ctrl)
	userHandler := NewHandler(hdl, mockUserService)
	router.GET("/logout", userHandler.Logout)

	obj := newHttpExcept(t, router).GET("/logout").
		Expect().
		Status(http.StatusOK).
		JSON().
		Object()

	obj.IsEmpty()
}

func TestUserHandler_Login(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	params := v1.LoginReq{
		Username: "admin",
		Password: "admin",
	}

	tk := genToken(t)
	mockUserService := userservice.NewMockService(ctrl)
	mockUserService.EXPECT().Login(gomock.Any(), &params).Return(&v1.LoginResp{Token: tk}, nil)

	userHandler := NewHandler(hdl, mockUserService)
	if err := userHandler.ConfigureSecurity(true, trustedProxyCIDRs); err != nil {
		t.Fatalf("configure security: %v", err)
	}
	localRouter := gin.New()
	localRouter.Use(
		middleware.CORSMiddleware(),
		middleware.ResponseLogMiddleware(logger),
		middleware.RequestLogMiddleware(logger),
	)
	localRouter.POST("/login", userHandler.Login)

	resp := performFormRequest(localRouter, http.MethodPost, "/login", url.Values{
		"username": []string{params.Username},
		"password": []string{params.Password},
	}, "127.0.0.1:1234", map[string]string{"X-Forwarded-Proto": "https"})
	if resp.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", resp.Code, resp.Body.String())
	}

	var got v1.LoginResp
	if err := json.Unmarshal(resp.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.Token != tk {
		t.Fatalf("token = %q, want %q", got.Token, tk)
	}
}

func TestUserHandler_Login_AllowsLocalHTTPByDefault(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	params := v1.LoginReq{
		Username: "admin",
		Password: "admin",
	}

	tk := genToken(t)
	mockUserService := userservice.NewMockService(ctrl)
	mockUserService.EXPECT().Login(gomock.Any(), &params).Return(&v1.LoginResp{Token: tk}, nil)

	userHandler := NewHandler(hdl, mockUserService)
	localRouter := gin.New()
	localRouter.Use(
		middleware.CORSMiddleware(),
		middleware.ResponseLogMiddleware(logger),
		middleware.RequestLogMiddleware(logger),
	)
	localRouter.POST("/login", userHandler.Login)

	resp := performFormRequest(localRouter, http.MethodPost, "/login", url.Values{
		"username": []string{params.Username},
		"password": []string{params.Password},
	}, "127.0.0.1:1234", nil)
	if resp.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", resp.Code, resp.Body.String())
	}
	if cookie := resp.Header().Get("Set-Cookie"); strings.Contains(cookie, "Secure") {
		t.Fatalf("set-cookie = %q, want insecure cookie for local http", cookie)
	}
}

func TestUserHandler_Login_ReturnsUnauthorizedForInvalidCredentials(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	params := v1.LoginReq{
		Username: "admin",
		Password: "wrong",
	}

	mockUserService := userservice.NewMockService(ctrl)
	mockUserService.EXPECT().Login(gomock.Any(), &params).Return(nil, v1.ErrorUserNameAndPassword)

	userHandler := NewHandler(hdl, mockUserService)
	localRouter := gin.New()
	localRouter.Use(
		middleware.CORSMiddleware(),
		middleware.ResponseLogMiddleware(logger),
		middleware.RequestLogMiddleware(logger),
	)
	localRouter.POST("/login", userHandler.Login)

	resp := performFormRequest(localRouter, http.MethodPost, "/login", url.Values{
		"username": []string{params.Username},
		"password": []string{params.Password},
	}, "127.0.0.1:1234", nil)
	if resp.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401, body = %s", resp.Code, resp.Body.String())
	}
}

func TestUserHandler_Login_RejectsInsecureRequest(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	params := v1.LoginReq{
		Username: "admin",
		Password: "admin",
	}

	localRouter := gin.New()
	localRouter.Use(
		middleware.CORSMiddleware(),
		middleware.ResponseLogMiddleware(logger),
		middleware.RequestLogMiddleware(logger),
	)

	mockUserService := userservice.NewMockService(ctrl)
	userHandler := NewHandler(hdl, mockUserService)
	if err := userHandler.ConfigureSecurity(true, trustedProxyCIDRs); err != nil {
		t.Fatalf("configure security: %v", err)
	}
	localRouter.POST("/login", userHandler.Login)

	newHttpExcept(t, localRouter).POST("/login").
		WithHeader("Content-Type", "application/x-www-form-urlencoded; charset=UTF-8").
		WithForm(params).
		Expect().
		Status(http.StatusForbidden)
}

func TestUserHandler_Login_RejectsSpoofedForwardedProto(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	params := v1.LoginReq{
		Username: "admin",
		Password: "admin",
	}

	localRouter := gin.New()
	localRouter.Use(
		middleware.CORSMiddleware(),
		middleware.ResponseLogMiddleware(logger),
		middleware.RequestLogMiddleware(logger),
	)

	mockUserService := userservice.NewMockService(ctrl)
	userHandler := NewHandler(hdl, mockUserService)
	if err := userHandler.ConfigureSecurity(true, trustedProxyCIDRs); err != nil {
		t.Fatalf("configure security: %v", err)
	}
	localRouter.POST("/login", userHandler.Login)

	resp := performFormRequest(localRouter, http.MethodPost, "/login", url.Values{
		"username": []string{params.Username},
		"password": []string{params.Password},
	}, "8.8.8.8:1234", map[string]string{"X-Forwarded-Proto": "https"})
	if resp.Code != http.StatusForbidden {
		t.Fatalf("status = %d, body = %s", resp.Code, resp.Body.String())
	}
}

func TestUserHandler_UpdatePassword_RejectsEmptyNewPassword(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	localRouter := gin.New()
	localRouter.Use(
		middleware.CORSMiddleware(),
		middleware.ResponseLogMiddleware(logger),
		middleware.RequestLogMiddleware(logger),
	)
	localRouter.Use(middleware.StrictAuth(j, logger))

	mockUserService := userservice.NewMockService(ctrl)
	userHandler := NewHandler(hdl, mockUserService)
	if err := userHandler.ConfigureSecurity(true, trustedProxyCIDRs); err != nil {
		t.Fatalf("configure security: %v", err)
	}
	localRouter.PUT("/update_password", userHandler.UpdatePassword)

	resp := performFormRequest(localRouter, http.MethodPut, "/update_password", url.Values{
		"old_password": []string{"admin"},
		"new_password": []string{""},
	}, "127.0.0.1:1234", map[string]string{
		"Token":             genToken(t),
		"X-Forwarded-Proto": "https",
	})
	if resp.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, body = %s", resp.Code, resp.Body.String())
	}
}

func TestUserHandler_Info(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	username := "admin"
	mockUserService := userservice.NewMockService(ctrl)
	mockUserService.EXPECT().Info(gomock.Any(), nil).Return(&v1.InfoResp{
		Username: username,
		Menus:    nil,
	}, nil)

	userHandler := NewHandler(hdl, mockUserService)
	router.Use(middleware.StrictAuth(j, logger))
	router.GET("/info", userHandler.Info)

	obj := newHttpExcept(t, router).GET("/info").
		WithHeader("Token", genToken(t)).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object()

	obj.Value("username").IsEqual(username)
}

func TestUserHandler_UpdatePassword(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	req := &v1.UpdatePasswordReq{
		OldPassword: "admin",
		NewPassword: "admin",
	}
	mockUserService := userservice.NewMockService(ctrl)
	mockUserService.EXPECT().UpdatePassword(gomock.Any(), req).Return(&v1.UpdatePasswordResp{}, nil)

	userHandler := NewHandler(hdl, mockUserService)
	if err := userHandler.ConfigureSecurity(true, trustedProxyCIDRs); err != nil {
		t.Fatalf("configure security: %v", err)
	}
	localRouter := gin.New()
	localRouter.Use(
		middleware.CORSMiddleware(),
		middleware.ResponseLogMiddleware(logger),
		middleware.RequestLogMiddleware(logger),
	)
	localRouter.Use(middleware.StrictAuth(j, logger))
	localRouter.PUT("/update_password", userHandler.UpdatePassword)

	resp := performFormRequest(localRouter, http.MethodPut, "/update_password", url.Values{
		"old_password": []string{req.OldPassword},
		"new_password": []string{req.NewPassword},
	}, "127.0.0.1:1234", map[string]string{
		"Token":             genToken(t),
		"X-Forwarded-Proto": "https",
	})
	if resp.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", resp.Code, resp.Body.String())
	}
}

func TestUserHandler_UpdatePassword_RejectsInsecureRequest(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	req := &v1.UpdatePasswordReq{
		OldPassword: "admin",
		NewPassword: "admin",
	}

	localRouter := gin.New()
	localRouter.Use(
		middleware.CORSMiddleware(),
		middleware.ResponseLogMiddleware(logger),
		middleware.RequestLogMiddleware(logger),
	)
	localRouter.Use(middleware.StrictAuth(j, logger))

	mockUserService := userservice.NewMockService(ctrl)
	userHandler := NewHandler(hdl, mockUserService)
	if err := userHandler.ConfigureSecurity(true, trustedProxyCIDRs); err != nil {
		t.Fatalf("configure security: %v", err)
	}
	localRouter.PUT("/update_password", userHandler.UpdatePassword)

	newHttpExcept(t, localRouter).PUT("/update_password").
		WithHeader("Token", genToken(t)).
		WithHeader("Content-Type", "application/x-www-form-urlencoded; charset=UTF-8").
		WithForm(req).
		Expect().
		Status(http.StatusForbidden)
}

func TestUserHandler_UpdatePassword_RejectsSpoofedForwardedProto(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	req := &v1.UpdatePasswordReq{
		OldPassword: "admin",
		NewPassword: "admin",
	}

	localRouter := gin.New()
	localRouter.Use(
		middleware.CORSMiddleware(),
		middleware.ResponseLogMiddleware(logger),
		middleware.RequestLogMiddleware(logger),
	)
	localRouter.Use(middleware.StrictAuth(j, logger))

	mockUserService := userservice.NewMockService(ctrl)
	userHandler := NewHandler(hdl, mockUserService)
	if err := userHandler.ConfigureSecurity(true, trustedProxyCIDRs); err != nil {
		t.Fatalf("configure security: %v", err)
	}
	localRouter.PUT("/update_password", userHandler.UpdatePassword)

	resp := performFormRequest(localRouter, http.MethodPut, "/update_password", url.Values{
		"old_password": []string{req.OldPassword},
		"new_password": []string{req.NewPassword},
	}, "8.8.8.8:1234", map[string]string{
		"Token":             genToken(t),
		"X-Forwarded-Proto": "https",
	})
	if resp.Code != http.StatusForbidden {
		t.Fatalf("status = %d, body = %s", resp.Code, resp.Body.String())
	}
}
