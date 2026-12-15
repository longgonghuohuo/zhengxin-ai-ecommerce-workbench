// operations-demo is an isolated, loopback-only preview. It never loads config.yaml,
// never registers provider configuration or model invocation routes, and keeps all
// demo data in its own SQLite file. Run the full Nuwa server for real model calls.
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	adapter "github.com/casbin/gorm-adapter/v3"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
	response "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	sysRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system/request"
	agentApi "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/api"
	agentModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/operations_analysis"
	teamService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/operations_analysis/service"
	orgModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	pluginUtils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"github.com/songzhibin97/gkit/cache/local_cache"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
func run() error {
	dir := flag.String("data-dir", "", "required isolated demo data directory")
	flag.Parse()
	if *dir == "" {
		return errors.New("请通过 -data-dir 指定独立演示数据目录")
	}
	if err := os.MkdirAll(*dir, 0700); err != nil {
		return err
	}
	db, err := gorm.Open(sqlite.Open(filepath.Join(*dir, "operations-demo.db")), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true, Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		return err
	}
	global.GVA_DB = db
	global.GVA_LOG = zap.NewExample()
	global.GVA_CONFIG.System.RouterPrefix = "/api"
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		return err
	}
	global.GVA_CONFIG.JWT.SigningKey = hex.EncodeToString(secret)
	global.GVA_CONFIG.JWT.ExpiresTime = "8h"
	global.GVA_CONFIG.JWT.BufferTime = "1m"
	global.GVA_CONFIG.JWT.Issuer = "operations-local-demo"
	global.BlackCache = local_cache.NewCache(local_cache.SetDefaultExpire(8 * time.Hour))
	if err := db.AutoMigrate(&adapter.CasbinRule{}, &agentModel.Agent{}, &agentModel.Project{}, &agentModel.AgentSession{}, &mmModel.Model{}, &mmModel.ModelProvider{}, &mmModel.ModelDefault{}, &system.SysApi{}, &system.SysAuthority{}, &system.SysBaseMenu{}, &system.SysOperationRecord{}, &system.SysUser{}, &orgModel.Tenant{}); err != nil {
		return err
	}
	authority := system.SysAuthority{AuthorityId: 888, AuthorityName: "本地演示管理员"}
	if err := db.Where("authority_id = ?", 888).FirstOrCreate(&authority).Error; err != nil {
		return err
	}
	name, kind := "本地演示组织", 1
	org := orgModel.Organizational{GVA_MODEL: global.GVA_MODEL{ID: 1}, Name: &name, Type: &kind}
	if err := db.FirstOrCreate(&org).Error; err != nil {
		return err
	}
	tenant := orgModel.Tenant{GVA_MODEL: global.GVA_MODEL{ID: 1}, Code: "operations-local-demo", Name: name, RootOrgID: 1, Status: orgModel.TenantStatusActive}
	if err := db.FirstOrCreate(&tenant).Error; err != nil {
		return err
	}
	user := system.SysUser{GVA_MODEL: global.GVA_MODEL{ID: 1}, UUID: uuid.New(), Username: "operations-demo", NickName: "演示管理员", AuthorityId: 888, OrgId: 1, TenantId: 1}
	if err := db.FirstOrCreate(&user).Error; err != nil {
		return err
	}
	utils.RegisterTenantAccessValidator(orgService.Service.Tenant.ValidateAccess)
	gin.SetMode(gin.ReleaseMode)
	engine := gin.New()
	engine.Use(gin.Recovery())
	// A fixed loopback host and same-origin policy keep this synthetic preview local.
	engine.Use(func(c *gin.Context) {
		if c.Request.Host != "127.0.0.1:8894" && c.Request.Host != "127.0.0.1:3014" {
			c.AbortWithStatus(http.StatusForbidden)
			return
		}
		origin := c.GetHeader("Origin")
		if origin != "" && origin != "http://127.0.0.1:3014" && origin != "http://127.0.0.1:8894" {
			c.AbortWithStatus(http.StatusForbidden)
			return
		}
		c.Next()
	})
	operations_analysis.Plugin.Register(engine)
	sessionAPI := system.SysApi{Path: "/agent/session/getAgentSessionList", Method: "GET", Description: "演示会话列表", ApiGroup: "演示"}
	if err := db.Where("path = ? AND method = ?", sessionAPI.Path, sessionAPI.Method).FirstOrCreate(&sessionAPI).Error; err != nil {
		return err
	}
	if err := pluginUtils.RegisterCasbinForAPIMethods("888", system.SysApi{Path: "/agent/session/getAgentSessionList", Method: "GET"}); err != nil {
		return err
	}
	if err := teamService.Service.Team.Initialize(context.Background(), 1, 1); err != nil {
		return err
	}
	// This session only authenticates the synthetic account in this isolated DB.
	// No login/password/API-key routes from the production application are exposed.
	engine.POST("/api/demo/createSession", func(c *gin.Context) {
		j := utils.NewJWT()
		token, err := j.CreateToken(j.CreateClaims(sysRequest.BaseClaims{ID: 1, UUID: user.UUID, Username: user.Username, NickName: user.NickName, AuthorityId: 888, OrgId: 1, TenantId: 1}))
		if err != nil {
			global.GVA_LOG.Error("创建演示会话失败", zap.Error(err))
			response.FailWithMessage("创建演示会话失败", c)
			return
		}
		response.OkWithData(gin.H{"token": token, "user": user}, c)
	})
	private := engine.Group("/api").Use(middleware.JWTAuth(), middleware.CasbinHandler())
	private.GET("/agent/session/getAgentSessionList", agentApi.Api.AgentSession.GetAgentSessionList)
	fmt.Println("运营分析小组本地演示后端：http://127.0.0.1:8894（隔离数据，无模型调用）")
	server := http.Server{Addr: "127.0.0.1:8894", Handler: engine, ReadHeaderTimeout: 5 * time.Second}
	return server.ListenAndServe()
}
