package api

import (
	"github.com/flametest/courier/internal/api/handler"
	"github.com/flametest/courier/internal/api/middleware"
	"github.com/flametest/courier/internal/config"
	"github.com/flametest/courier/internal/container"
	"github.com/flametest/courier/internal/service"
	"github.com/flametest/courier/internal/service/taskd"
	"github.com/flametest/vita/vserver"
)

type App struct {
	container.Container
	taskdClient *taskd.Client
	taskdCfg    config.TaskdConfig
	emailCfg    config.EmailConfig
}

func NewApp(c container.Container, taskdClient *taskd.Client, taskdCfg config.TaskdConfig, emailCfg config.EmailConfig) *App {
	return &App{Container: c, taskdClient: taskdClient, taskdCfg: taskdCfg, emailCfg: emailCfg}
}

func (a *App) Router(server vserver.Server) vserver.Server {
	srv := server.(*vserver.EchoServer)
	e := srv.GetEchoServer()

	// Pre runs before every Use middleware — in particular before vita's
	// APILogMiddleware, which snapshots the request body into the access log.
	// The redactor swaps provider secrets out of that snapshot; handlers bind
	// the stashed original (see handler.bindBody).
	e.Pre(middleware.SanitizeProviderSecrets())

	templateService := service.NewEmailTemplateService(a.Container)
	providerService := service.NewEmailProviderService(a.Container)
	logService := service.NewEmailLogService(a.Container)
	sendService := service.NewEmailSendService(a.Container, a.taskdClient, a.emailCfg, templateService, providerService)

	providerHandler := handler.NewEmailProviderHandler(providerService, sendService)
	templateHandler := handler.NewEmailTemplateHandler(templateService)
	logHandler := handler.NewEmailLogHandler(logService)
	sendHandler := handler.NewEmailSendHandler(sendService, a.taskdCfg.CallbackToken)

	// send + taskd callback
	e.POST("/v1/emails/send", sendHandler.SendEmail)
	e.POST("/v1/emails/execute", sendHandler.ExecuteEmail)

	// email providers
	e.POST("/v1/email-providers", providerHandler.Create)
	e.POST("/v1/email-providers/list", providerHandler.List)
	e.GET("/v1/email-providers/:id", providerHandler.Get)
	e.POST("/v1/email-providers/:id/edit", providerHandler.Edit)
	e.POST("/v1/email-providers/:id/test", providerHandler.Test)
	e.POST("/v1/email-providers/:id/delete", providerHandler.Delete)

	// email templates
	e.POST("/v1/email-templates", templateHandler.Create)
	e.POST("/v1/email-templates/list", templateHandler.List)
	e.POST("/v1/email-templates/preview", templateHandler.Preview)
	e.GET("/v1/email-templates/:id", templateHandler.Get)
	e.POST("/v1/email-templates/:id/edit", templateHandler.Edit)
	e.POST("/v1/email-templates/:id/activate", templateHandler.Activate)
	e.POST("/v1/email-templates/:id/deactivate", templateHandler.Deactivate)
	e.POST("/v1/email-templates/:id/delete", templateHandler.Delete)

	// email logs
	e.POST("/v1/email-logs/list", logHandler.List)
	e.GET("/v1/email-logs/:id", logHandler.Get)

	return srv
}
