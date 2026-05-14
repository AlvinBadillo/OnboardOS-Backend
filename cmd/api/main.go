package main

import (
	"context"
	"log"
	"path/filepath"
	"time"

	_ "onboarding-backend/docs"
	appauth "onboarding-backend/internal/auth"
	"onboarding-backend/internal/config"
	"onboarding-backend/internal/data_access"
	"onboarding-backend/internal/handlers"
	"onboarding-backend/internal/services"
	"onboarding-backend/internal/storage"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title Onboarding Backend API
// @version 1.0
// @description Gin API for clients, onboarding templates, onboarding instances, phases, steps, and blockers.
// @description Protected routes require a verified JWT session cookie or Authorization Bearer token. X-User-Id is accepted only when DEV_AUTH_ENABLED=true.
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Bearer JWT returned by /auth/login. Browser clients can use the HttpOnly session cookie set by /auth/login instead.
// @tag.name Health
// @tag.description Service liveness and database connectivity checks.
// @tag.name Users
// @tag.description App users and owner-assignment lookup data.
// @tag.name Clients
// @tag.description Client records and client detail retrieval.
// @tag.name Onboarding Templates
// @tag.description Template definitions used to build onboarding pipelines.
// @tag.name Onboarding Instances
// @tag.description Live onboarding pipelines created from templates.
// @tag.name Phase Templates
// @tag.description Reusable phase definitions within onboarding templates.
// @tag.name Phase Instances
// @tag.description Runtime onboarding phases, including client-specific phases.
// @tag.name Step Templates
// @tag.description Reusable step definitions within phase templates.
// @tag.name Step Instances
// @tag.description Runtime onboarding steps, including owner and status updates.
// @tag.name Step Blockers
// @tag.description Blockers attached to step instances.
func main() {
	// Load env config (PORT, DATABASE_URL)
	cfg := config.Load()

	// Create DB pool
	ctx := context.Background()
	dbPool, err := config.NewDBPool(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer dbPool.Close()

	// Small retry loop so first boot is smooth when DB is still starting.
	for i := 1; i <= 10; i++ {
		pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		err := dbPool.Ping(pingCtx)
		cancel()

		if err == nil {
			log.Println("database connection: ok")
			break
		}

		log.Printf("database ping failed (attempt %d/10): %v", i, err)
		time.Sleep(2 * time.Second)

		if i == 10 {
			log.Fatal("database not reachable after retries")
		}
	}

	startupSQLDir := filepath.Join("dev", "db")
	if err := config.ApplyStartupSQLFiles(ctx, dbPool, startupSQLDir, cfg.StartupSeedMode); err != nil {
		log.Fatalf("apply startup sql files: %v", err)
	}
	log.Printf("startup sql applied from %s with seed mode %s", startupSQLDir, cfg.StartupSeedMode)

	// Wire stores/services (even if you haven't hooked handlers/routes yet)
	userStore := data_access.NewUserStore(dbPool)
	tokenManager, err := appauth.NewTokenManager(cfg.AuthSecret, "onboarding-backend", cfg.AuthTokenTTL)
	if err != nil {
		log.Fatalf("configure auth tokens: %v", err)
	}
	clientStore := data_access.NewClientStore(dbPool)
	onboardingTemplateStore := data_access.NewOnboardingTemplateStore(dbPool)
	phaseTemplateStore := data_access.NewPhaseTemplateStore(dbPool)
	stepTemplateStore := data_access.NewStepTemplateStore(dbPool)
	clientSvc := services.NewClientService(userStore, clientStore)
	userSvc := services.NewUserService(userStore)
	authSvc := services.NewAuthService(userStore, tokenManager)
	onboardingTemplateSvc := services.NewOnboardingTemplateService(onboardingTemplateStore, onboardingTemplateStore)
	phaseTemplateSvc := services.NewPhaseTemplateService(phaseTemplateStore, phaseTemplateStore)
	stepTemplateSvc := services.NewStepTemplateService(stepTemplateStore, stepTemplateStore)
	clientHTTP := &handlers.ClientHTTP{Svc: clientSvc}
	userHTTP := &handlers.UserHTTP{Svc: userSvc}
	authHTTP := &handlers.AuthHTTP{
		Svc:          authSvc,
		CookieName:   cfg.AuthCookieName,
		CookieSecure: cfg.AuthCookieSecure,
		TokenTTL:     cfg.AuthTokenTTL,
	}
	onboardingTemplateHTTP := &handlers.OnboardingTemplateHTTP{Svc: onboardingTemplateSvc}
	instanceStore := data_access.NewOnboardingInstanceStore(dbPool)
	instanceSvc := services.NewOnboardingInstanceService(instanceStore)
	instanceHTTP := &handlers.OnboardingInstanceHTTP{Svc: instanceSvc}
	phaseInstanceStore := data_access.NewPhaseInstanceStore(dbPool)
	phaseInstanceSvc := services.NewPhaseInstanceService(phaseInstanceStore)
	phaseInstanceHTTP := &handlers.PhaseInstanceHTTP{Svc: phaseInstanceSvc}
	stepInstanceStore := data_access.NewStepInstanceStore(dbPool)
	stepInstanceSvc := services.NewStepInstanceService(stepInstanceStore)
	stepInstanceHTTP := &handlers.StepInstanceHTTP{Svc: stepInstanceSvc}
	stepBlockerSvc := services.NewStepBlockerService(stepInstanceStore)
	stepBlockerHTTP := &handlers.StepBlockerHTTP{Svc: stepBlockerSvc}
	attachmentStorage := storage.NewLocalAttachmentStorage(filepath.Join("tmp", "attachments"))
	stepAttachmentSvc := services.NewStepAttachmentService(stepInstanceStore, attachmentStorage)
	stepAttachmentHTTP := &handlers.StepAttachmentHTTP{Svc: stepAttachmentSvc}
	phaseTemplateHTTP := &handlers.PhaseTemplateHTTP{Svc: phaseTemplateSvc}
	stepTemplateHTTP := &handlers.StepTemplateHTTP{Svc: stepTemplateSvc}
	healthHTTP := &handlers.HealthHTTP{DB: dbPool}

	// Gin
	r := gin.Default()

	r.GET("/health", healthHTTP.Health)
	r.GET("/db-check", healthHTTP.DBCheck)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	authMiddleware := appauth.Middleware{
		Tokens:         tokenManager,
		Users:          userStore,
		CookieName:     cfg.AuthCookieName,
		DevAuthEnabled: cfg.DevAuthEnabled,
	}

	registerRoutes := func(base *gin.RouterGroup) {
		base.POST("/auth/login", authHTTP.Login)
		base.POST("/auth/logout", authHTTP.Logout)

		protected := base.Group("/")
		protected.Use(authMiddleware.Require())
		protected.GET("/auth/me", authHTTP.Me)
		protected.POST("/clients", clientHTTP.CreateClient)
		protected.GET("/clients", clientHTTP.ListClients)
		protected.GET("/clients/:client_id", clientHTTP.GetClientByID)
		protected.PATCH("/clients/:client_id", clientHTTP.UpdateClient)
		protected.POST("/users", userHTTP.CreateUser)
		protected.GET("/users", userHTTP.ListUsers)
		protected.GET("/users/:user_id", userHTTP.GetUserByID)
		protected.PATCH("/users/:user_id", userHTTP.UpdateUser)
		protected.DELETE("/users/:user_id", userHTTP.DeleteUser)
		protected.PATCH("/users/:user_id/roles", userHTTP.UpdateUserRoles)
		protected.PATCH("/users/:user_id/lifecycle", userHTTP.SetUserActive)
		protected.POST("/users/:user_id/transfer-work", userHTTP.TransferActiveWork)
		protected.POST("/onboarding-templates", onboardingTemplateHTTP.CreateOnboardingTemplate)
		protected.POST("/onboarding-instances", instanceHTTP.CreateOnboardingInstance)
		protected.GET("/onboarding-instances", instanceHTTP.ListOnboardingInstances)
		protected.GET("/onboarding-instances/:instance_id", instanceHTTP.GetOnboardingInstance)
		protected.DELETE("/onboarding-instances/:instance_id", instanceHTTP.DeleteOnboardingInstance)
		protected.POST("/phase-instances", phaseInstanceHTTP.CreatePhaseInstance)
		protected.POST("/onboarding-instances/:instance_id/phases", phaseInstanceHTTP.CreateClientPhase)
		protected.PATCH("/phase-instances/:phase_instance_id/client", phaseInstanceHTTP.UpdateClientPhase)
		protected.DELETE("/phase-instances/:phase_instance_id/client", phaseInstanceHTTP.DeleteClientPhase)
		protected.PATCH("/phase-instances/:phase_instance_id/complete", phaseInstanceHTTP.CompletePhase)
		protected.POST("/step-instances", stepInstanceHTTP.CreateStepInstance)
		protected.POST("/phase-instances/:phase_instance_id/steps", stepInstanceHTTP.CreateClientStep)
		protected.PATCH("/step-instances/:step_instance_id/owner", stepInstanceHTTP.AssignStepOwner)
		protected.PATCH("/step-instances/:step_instance_id/notes", stepInstanceHTTP.UpdateStepNotes)
		protected.PATCH("/step-instances/:step_instance_id/status", stepInstanceHTTP.UpdateStepStatus)
		protected.POST("/step-instances/:step_instance_id/submit", stepInstanceHTTP.SubmitStepForApproval)
		protected.POST("/step-instances/:step_instance_id/approve", stepInstanceHTTP.ApproveSubmittedStep)
		protected.POST("/step-instances/:step_instance_id/reject", stepInstanceHTTP.RejectSubmittedStep)
		protected.POST("/step-instances/:step_instance_id/blockers", stepBlockerHTTP.CreateStepBlocker)
		protected.POST("/step-instances/:step_instance_id/attachments", stepAttachmentHTTP.UploadStepAttachment)
		protected.GET("/step-instances/:step_instance_id/attachments", stepAttachmentHTTP.ListStepAttachments)
		protected.GET("/step-attachments/:attachment_id", stepAttachmentHTTP.GetStepAttachment)
		protected.DELETE("/step-attachments/:attachment_id", stepAttachmentHTTP.DeleteStepAttachment)
		protected.PATCH("/step-blockers/:blocker_id/status", stepBlockerHTTP.UpdateStepBlockerStatus)
		protected.POST("/step-blockers/:blocker_id/close", stepBlockerHTTP.CloseStepBlocker)

		protected.GET("/onboarding-templates", onboardingTemplateHTTP.ListOnboardingTemplates)
		protected.GET("/onboarding-templates/:template_id", onboardingTemplateHTTP.GetOnboardingTemplateByID)
		protected.PATCH("/onboarding-templates/:template_id", onboardingTemplateHTTP.UpdateOnboardingTemplate)
		protected.PATCH("/onboarding-templates/:template_id/publish", onboardingTemplateHTTP.PublishOnboardingTemplate)
		protected.GET("/phase-templates", phaseTemplateHTTP.ListPhaseTemplates)
		protected.GET("/phase-templates/:phase_template_id", phaseTemplateHTTP.GetPhaseTemplateByID)
		protected.PATCH("/phase-templates/:phase_template_id", phaseTemplateHTTP.UpdatePhaseTemplate)
		protected.DELETE("/phase-templates/:phase_template_id", phaseTemplateHTTP.DeletePhaseTemplate)
		protected.POST("/onboarding-templates/:template_id/phases", phaseTemplateHTTP.AddPhaseToOnboardingTemplate)
		protected.POST("/onboarding-templates/:template_id/phases/reuse", phaseTemplateHTTP.ReusePhaseToOnboardingTemplate)
		protected.POST("/onboarding-templates/:template_id/phases/reorder", phaseTemplateHTTP.ReorderPhasesInTemplate)
		protected.GET("/step-templates", stepTemplateHTTP.ListStepTemplates)
		protected.GET("/step-templates/:step_template_id", stepTemplateHTTP.GetStepTemplateByID)
		protected.PATCH("/step-templates/:step_template_id", stepTemplateHTTP.UpdateStepTemplate)
		protected.DELETE("/step-templates/:step_template_id", stepTemplateHTTP.DeleteStepTemplate)
		protected.POST("/phase-templates/:phase_template_id/steps", stepTemplateHTTP.AddStepToPhaseTemplate)
		protected.POST("/phase-templates/:phase_template_id/steps/reuse", stepTemplateHTTP.ReuseStepToPhaseTemplate)
		protected.POST("/phase-templates/:phase_template_id/steps/reorder", stepTemplateHTTP.ReorderStepsInPhase)
	}

	registerRoutes(r.Group(""))
	registerRoutes(r.Group("/api/backend"))
	log.Printf("listening on :%s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
