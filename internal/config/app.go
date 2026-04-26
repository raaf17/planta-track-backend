package config

import (
	"context"

	firebase "firebase.google.com/go/v4"
	"github.com/gofiber/fiber/v2"
	"github.com/raaf17/planta-track-backend/internal/delivery/http/controller"
	"github.com/raaf17/planta-track-backend/internal/delivery/http/middleware"
	"github.com/raaf17/planta-track-backend/internal/delivery/http/route"
	"github.com/raaf17/planta-track-backend/internal/delivery/http/websocket"
	deliveryMsg "github.com/raaf17/planta-track-backend/internal/delivery/messaging"
	"github.com/raaf17/planta-track-backend/internal/gateway/messaging"
	"github.com/raaf17/planta-track-backend/internal/gateway/realtime"
	"github.com/raaf17/planta-track-backend/internal/gateway/storage"
	"github.com/raaf17/planta-track-backend/internal/repository"
	"github.com/raaf17/planta-track-backend/internal/usecase"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

func NewApp(v *viper.Viper) *fiber.App {
	log := NewLogrus(v)
	validate := NewValidator()

	db := NewDatabase(v, log)
	rdb := NewRedis(v, log)
	minioC := NewMinIO(v, log)
	fbApp := NewFirebase(v, log)
	fcmCli, _ := fbApp.Messaging(context.Background())

	userRepo := repository.NewUserRepository(db)
	roleRepo := repository.NewRoleRepository(db)
	sessionRepo := repository.NewSessionRepository(db, rdb)
	kebunRepo := repository.NewKebunRepository(db)
	blokRepo := repository.NewBlokRepository(db)
	jenisAktivitasRepo := repository.NewJenisAktivitasRepository(db)
	absensiRepo := repository.NewAbsensiRepository(db)
	aktivitasRepo := repository.NewAktivitasRepository(db)
	workOrderRepo := repository.NewWorkOrderRepository(db)
	penggajianRepo := repository.NewPenggajianRepository(db)
	trackerRepo := repository.NewTrackerRepository(db, rdb)
	petaRepo := repository.NewPetaRepository(db)
	notifRepo := repository.NewNotificationRepository(db)
	syncRepo := repository.NewSyncRepository(db)
	auditRepo := repository.NewAuditRepository(db)
	settingRepo := repository.NewSettingRepository(db)
	_ = roleRepo
	_ = jenisAktivitasRepo

	trackerHub := realtime.NewTrackerHub(log)
	storageGW := storage.NewFileStorage(minioC, log)
	notifProducer := messaging.NewNotificationProducer(fcmCli, sessionRepo, notifRepo, log)

	authUC := usecase.NewAuthUseCase(userRepo, sessionRepo, notifProducer, log, validate)
	userUC := usecase.NewUserUseCase(userRepo, log, validate)
	kebunUC := usecase.NewKebunUseCase(kebunRepo, log, validate)
	blokUC := usecase.NewBlokUseCase(blokRepo, log, validate)
	absensiUC := usecase.NewAbsensiUseCase(absensiRepo, petaRepo, notifProducer, storageGW, log, validate)
	aktivitasUC := usecase.NewAktivitasUseCase(aktivitasRepo, notifProducer, log, validate)
	workOrderUC := usecase.NewWorkOrderUseCase(workOrderRepo, notifProducer, log, validate)
	penggajianUC := usecase.NewPenggajianUseCase(penggajianRepo, absensiRepo, aktivitasRepo, settingRepo, storageGW, notifProducer, log, validate)
	trackerUC := usecase.NewTrackerUseCase(trackerRepo, petaRepo, notifProducer, trackerHub, log)
	petaUC := usecase.NewPetaUseCase(petaRepo, log, validate)
	notifUC := usecase.NewNotificationUseCase(notifRepo, log)
	syncUC := usecase.NewSyncUseCase(absensiUC, aktivitasUC, trackerUC, syncRepo, log)
	exportUC := usecase.NewExportUseCase(absensiRepo, aktivitasRepo, penggajianRepo, storageGW, log)
	uploadUC := usecase.NewUploadUseCase(storageGW, log, validate)
	dashboardUC := usecase.NewDashboardUseCase(absensiRepo, aktivitasRepo, penggajianRepo, trackerRepo, log)
	settingUC := usecase.NewSettingUseCase(settingRepo, storageGW, log, validate)

	authCtrl := controller.NewAuthController(authUC, log)
	userCtrl := controller.NewUserController(userUC, log)
	kebunCtrl := controller.NewKebunController(kebunUC, log)
	blokCtrl := controller.NewBlokController(blokUC, log)
	absensiCtrl := controller.NewAbsensiController(absensiUC, log)
	aktivitasCtrl := controller.NewAktivitasController(aktivitasUC, log)
	workOrderCtrl := controller.NewWorkOrderController(workOrderUC, log)
	penggajianCtrl := controller.NewPenggajianController(penggajianUC, log)
	trackerCtrl := controller.NewTrackerController(trackerUC, log)
	petaCtrl := controller.NewPetaController(petaUC, log)
	notifCtrl := controller.NewNotificationController(notifUC, log)
	syncCtrl := controller.NewSyncController(syncUC, log)
	exportCtrl := controller.NewExportController(exportUC, log)
	uploadCtrl := controller.NewUploadController(uploadUC, log)
	dashboardCtrl := controller.NewDashboardController(dashboardUC, log)
	settingCtrl := controller.NewSettingController(settingUC, log)
	healthCtrl := controller.NewHealthController(db, rdb, minioC, log)

	trackerWS := websocket.NewTrackerWS(trackerHub, authUC, log)
	go trackerHub.Run()

	authMid := middleware.NewAuthMiddleware(authUC, log)
	rbacMid := middleware.NewRBACMiddleware(log)
	auditMid := middleware.NewAuditMiddleware(auditRepo, log)

	app := NewFiber(v)

	route.Setup(
		app,
		authCtrl, userCtrl, kebunCtrl, blokCtrl,
		absensiCtrl, aktivitasCtrl, workOrderCtrl,
		penggajianCtrl, trackerCtrl, petaCtrl,
		notifCtrl, syncCtrl, exportCtrl, uploadCtrl,
		dashboardCtrl, settingCtrl, healthCtrl,
		trackerWS,
		authMid, rbacMid, auditMid,
	)

	return app
}

type Worker struct {
	NotifConsumer  *deliveryMsg.NotificationConsumer
	ExportConsumer *deliveryMsg.ExportConsumer
	SyncConsumer   *deliveryMsg.SyncConsumer
	WorkOrderUC    usecase.WorkOrderUseCase
	TrackerRepo    repository.TrackerRepository
	SettingRepo    repository.SettingRepository
	Log            *logrus.Logger
}

func NewWorker(v *viper.Viper) *Worker {
	log := NewLogrus(v)
	validate := NewValidator()
	db := NewDatabase(v, log)
	rdb := NewRedis(v, log)
	minioC := NewMinIO(v, log)
	fbApp := &firebase.App{}
	fbApp, _ = firebase.NewApp(context.Background(), nil)
	_ = fbApp

	fbAppReal := NewFirebase(v, log)
	fcmCli, _ := fbAppReal.Messaging(context.Background())

	sessionRepo := repository.NewSessionRepository(db, rdb)
	notifRepo := repository.NewNotificationRepository(db)
	absensiRepo := repository.NewAbsensiRepository(db)
	aktivitasRepo := repository.NewAktivitasRepository(db)
	penggajianRepo := repository.NewPenggajianRepository(db)
	workOrderRepo := repository.NewWorkOrderRepository(db)
	trackerRepo := repository.NewTrackerRepository(db, rdb)
	settingRepo := repository.NewSettingRepository(db)

	storageGW := storage.NewFileStorage(minioC, log)
	notifProducer := messaging.NewNotificationProducer(fcmCli, sessionRepo, notifRepo, log)

	notifUC := usecase.NewNotificationUseCase(notifRepo, log)
	exportUC := usecase.NewExportUseCase(absensiRepo, aktivitasRepo, penggajianRepo, storageGW, log)
	workOrderUC := usecase.NewWorkOrderUseCase(workOrderRepo, notifProducer, log, validate)

	notifConsumer := deliveryMsg.NewNotificationConsumer(notifUC, rdb, log)
	exportConsumer := deliveryMsg.NewExportConsumer(exportUC, rdb, log)
	syncConsumer := deliveryMsg.NewSyncConsumer(rdb, log)

	return &Worker{
		NotifConsumer:  notifConsumer,
		ExportConsumer: exportConsumer,
		SyncConsumer:   syncConsumer,
		WorkOrderUC:    workOrderUC,
		TrackerRepo:    trackerRepo,
		SettingRepo:    settingRepo,
		Log:            log,
	}
}
