package main

import (
	"context"
	"log"
	"path/filepath"
	"time"

	_ "onboarding-backend/docs"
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
// @description Protected routes use the development-only X-User-Id header. The middleware copies that header into Gin context as user_id.
// @BasePath /
// @securityDefinitions.apikey DevUserIDAuth
// @in header
// @name X-User-Id
// @description Development-only auth header. Supply an existing app user UUID. Missing headers return 401 on protected routes.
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
	if err := config.ApplyStartupSQLFiles(ctx, dbPool, startupSQLDir); err != nil {
		log.Fatalf("apply startup sql files: %v", err)
	}
	log.Printf("startup sql applied from %s", startupSQLDir)

	// Wire stores/services (even if you haven't hooked handlers/routes yet)
	userStore := data_access.NewUserStore(dbPool)
	clientStore := data_access.NewClientStore(dbPool)
	onboardingTemplateStore := data_access.NewOnboardingTemplateStore(dbPool)
	phaseTemplateStore := data_access.NewPhaseTemplateStore(dbPool)
	stepTemplateStore := data_access.NewStepTemplateStore(dbPool)
	clientSvc := services.NewClientService(userStore, clientStore)
	userSvc := services.NewUserService(userStore)
	onboardingTemplateSvc := services.NewOnboardingTemplateService(onboardingTemplateStore, onboardingTemplateStore)
	phaseTemplateSvc := services.NewPhaseTemplateService(phaseTemplateStore, phaseTemplateStore)
	stepTemplateSvc := services.NewStepTemplateService(stepTemplateStore, stepTemplateStore)
	clientHTTP := &handlers.ClientHTTP{Svc: clientSvc}
	userHTTP := &handlers.UserHTTP{Svc: userSvc}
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

	// TEMP DEV AUTH (until real auth exists)
	r.Use(func(c *gin.Context) {
		userID := c.GetHeader("X-User-Id")
		if userID != "" {
			c.Set("user_id", userID)
		}
		c.Next()
	})
	r.GET("/health", healthHTTP.Health)
	r.GET("/db-check", healthHTTP.DBCheck)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	r.POST("/clients", clientHTTP.CreateClient)
	r.GET("/clients", clientHTTP.ListClients)
	r.GET("/clients/:client_id", clientHTTP.GetClientByID)
	r.PATCH("/clients/:client_id", clientHTTP.UpdateClient)
	r.POST("/users", userHTTP.CreateUser)
	r.GET("/users", userHTTP.ListUsers)
	r.GET("/users/:user_id", userHTTP.GetUserByID)
	r.POST("/onboarding-templates", onboardingTemplateHTTP.CreateOnboardingTemplate)
	r.POST("/onboarding-instances", instanceHTTP.CreateOnboardingInstance)
	r.GET("/onboarding-instances", instanceHTTP.ListOnboardingInstances)
	r.GET("/onboarding-instances/:instance_id", instanceHTTP.GetOnboardingInstance)
	r.DELETE("/onboarding-instances/:instance_id", instanceHTTP.DeleteOnboardingInstance)
	r.POST("/phase-instances", phaseInstanceHTTP.CreatePhaseInstance)
	r.POST("/onboarding-instances/:instance_id/phases", phaseInstanceHTTP.CreateClientPhase)
	r.PATCH("/phase-instances/:phase_instance_id/client", phaseInstanceHTTP.UpdateClientPhase)
	r.DELETE("/phase-instances/:phase_instance_id/client", phaseInstanceHTTP.DeleteClientPhase)
	r.PATCH("/phase-instances/:phase_instance_id/complete", phaseInstanceHTTP.CompletePhase)
	r.POST("/step-instances", stepInstanceHTTP.CreateStepInstance)
	r.POST("/phase-instances/:phase_instance_id/steps", stepInstanceHTTP.CreateClientStep)
	r.PATCH("/step-instances/:step_instance_id/owner", stepInstanceHTTP.AssignStepOwner)
	r.PATCH("/step-instances/:step_instance_id/approver", stepInstanceHTTP.AssignStepApprover)
	r.PATCH("/step-instances/:step_instance_id/status", stepInstanceHTTP.UpdateStepStatus)
	r.POST("/step-instances/:step_instance_id/submit", stepInstanceHTTP.SubmitStepForApproval)
	r.POST("/step-instances/:step_instance_id/approve", stepInstanceHTTP.ApproveSubmittedStep)
	r.POST("/step-instances/:step_instance_id/reject", stepInstanceHTTP.RejectSubmittedStep)
	r.POST("/step-instances/:step_instance_id/blockers", stepBlockerHTTP.CreateStepBlocker)
	r.POST("/step-instances/:step_instance_id/attachments", stepAttachmentHTTP.UploadStepAttachment)
	r.GET("/step-instances/:step_instance_id/attachments", stepAttachmentHTTP.ListStepAttachments)
	r.GET("/step-attachments/:attachment_id", stepAttachmentHTTP.GetStepAttachment)
	r.PATCH("/step-blockers/:blocker_id/status", stepBlockerHTTP.UpdateStepBlockerStatus)
	r.POST("/step-blockers/:blocker_id/close", stepBlockerHTTP.CloseStepBlocker)

	r.GET("/onboarding-templates", onboardingTemplateHTTP.ListOnboardingTemplates)
	r.GET("/onboarding-templates/:template_id", onboardingTemplateHTTP.GetOnboardingTemplateByID)
	r.PATCH("/onboarding-templates/:template_id", onboardingTemplateHTTP.UpdateOnboardingTemplate)
	r.PATCH("/onboarding-templates/:template_id/publish", onboardingTemplateHTTP.PublishOnboardingTemplate)
	r.GET("/phase-templates", phaseTemplateHTTP.ListPhaseTemplates)
	r.GET("/phase-templates/:phase_template_id", phaseTemplateHTTP.GetPhaseTemplateByID)
	r.PATCH("/phase-templates/:phase_template_id", phaseTemplateHTTP.UpdatePhaseTemplate)
	r.DELETE("/phase-templates/:phase_template_id", phaseTemplateHTTP.DeletePhaseTemplate)
	r.POST("/onboarding-templates/:template_id/phases", phaseTemplateHTTP.AddPhaseToOnboardingTemplate)
	r.POST("/onboarding-templates/:template_id/phases/reuse", phaseTemplateHTTP.ReusePhaseToOnboardingTemplate)
	r.POST("/onboarding-templates/:template_id/phases/reorder", phaseTemplateHTTP.ReorderPhasesInTemplate)
	r.GET("/step-templates", stepTemplateHTTP.ListStepTemplates)
	r.GET("/step-templates/:step_template_id", stepTemplateHTTP.GetStepTemplateByID)
	r.PATCH("/step-templates/:step_template_id", stepTemplateHTTP.UpdateStepTemplate)
	r.DELETE("/step-templates/:step_template_id", stepTemplateHTTP.DeleteStepTemplate)
	r.POST("/phase-templates/:phase_template_id/steps", stepTemplateHTTP.AddStepToPhaseTemplate)
	r.POST("/phase-templates/:phase_template_id/steps/reuse", stepTemplateHTTP.ReuseStepToPhaseTemplate)
	r.POST("/phase-templates/:phase_template_id/steps/reorder", stepTemplateHTTP.ReorderStepsInPhase)
	log.Printf("listening on :%s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
