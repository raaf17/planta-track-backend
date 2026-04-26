package route

import (
	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
	"github.com/raaf17/planta-track-backend/internal/delivery/http/controller"
	"github.com/raaf17/planta-track-backend/internal/delivery/http/middleware"
	ws "github.com/raaf17/planta-track-backend/internal/delivery/http/websocket"
)

func Setup(
	app *fiber.App,
	authCtrl *controller.AuthController,
	userCtrl *controller.UserController,
	kebunCtrl *controller.KebunController,
	blokCtrl *controller.BlokController,
	absensiCtrl *controller.AbsensiController,
	aktivitasCtrl *controller.AktivitasController,
	workOrderCtrl *controller.WorkOrderController,
	penggajianCtrl *controller.PenggajianController,
	trackerCtrl *controller.TrackerController,
	petaCtrl *controller.PetaController,
	notifCtrl *controller.NotificationController,
	syncCtrl *controller.SyncController,
	exportCtrl *controller.ExportController,
	uploadCtrl *controller.UploadController,
	dashboardCtrl *controller.DashboardController,
	settingCtrl *controller.SettingController,
	healthCtrl *controller.HealthController,
	trackerWS *ws.TrackerWS,
	authMid *middleware.AuthMiddleware,
	rbacMid *middleware.RBACMiddleware,
	auditMid *middleware.AuditMiddleware,
) {
	app.Get("/health", healthCtrl.Health)
	app.Get("/health/ready", healthCtrl.Ready)

	app.Use("/ws", trackerWS.Upgrade)
	app.Get("/ws/tracker", websocket.New(trackerWS.Handle))

	api := app.Group("/api/v1")

	auth := api.Group("/auth")
	auth.Post("/login", authCtrl.Login)
	auth.Post("/refresh", authCtrl.Refresh)

	authP := api.Group("/auth", authMid.Authenticate)
	authP.Post("/logout", authCtrl.Logout)
	authP.Post("/logout-all", authCtrl.LogoutAll)
	authP.Get("/me", authCtrl.Me)
	authP.Put("/change-password", authCtrl.ChangePassword)
	authP.Get("/sessions", authCtrl.GetSessions)
	authP.Delete("/sessions/:id", authCtrl.RevokeSession)
	authP.Post("/fcm-token", authCtrl.RegisterFCMToken)

	master := api.Group("/master", authMid.Authenticate, auditMid.AuditLog)

	users := master.Group("/users")
	users.Get("", userCtrl.FindAll)
	users.Post("", userCtrl.Create)
	users.Get("/:id", userCtrl.FindByID)
	users.Put("/:id", userCtrl.Update)
	users.Delete("/:id", userCtrl.Delete)

	kebun := master.Group("/kebun")
	kebun.Get("", kebunCtrl.FindAll)
	kebun.Post("", kebunCtrl.Create)
	kebun.Get("/:id", kebunCtrl.FindByID)
	kebun.Put("/:id", kebunCtrl.Update)
	kebun.Delete("/:id", kebunCtrl.Delete)

	blok := master.Group("/blok")
	blok.Get("", blokCtrl.FindByKebun)
	blok.Post("", blokCtrl.Create)
	blok.Get("/:id", blokCtrl.FindByID)
	blok.Put("/:id", blokCtrl.Update)
	blok.Delete("/:id", blokCtrl.Delete)

	upload := api.Group("/upload", authMid.Authenticate)
	upload.Post("/image", uploadCtrl.UploadImage)
	upload.Post("/document", uploadCtrl.UploadDocument)
	upload.Get("/signed-url/:key", uploadCtrl.GetSignedURL)
	upload.Delete("/*", uploadCtrl.Delete)

	tracker := api.Group("/tracker", authMid.Authenticate)
	tracker.Post("/location", trackerCtrl.SaveLocation)
	tracker.Get("/live", trackerCtrl.GetLive)
	tracker.Get("/live/stream", trackerCtrl.LiveStream)
	tracker.Get("/history/:user_id", trackerCtrl.GetHistory)
	tracker.Get("/geofence/check", trackerCtrl.CheckGeofence)

	absensi := api.Group("/absensi", authMid.Authenticate)
	absensi.Post("/check-in", absensiCtrl.CheckIn)
	absensi.Post("/check-out", absensiCtrl.CheckOut)
	absensi.Get("/today", absensiCtrl.Today)
	absensi.Get("/history", absensiCtrl.History)
	absensi.Get("/rekap-bulanan", absensiCtrl.RekapBulanan)
	absensi.Get("/matrix", absensiCtrl.Matrix)
	absensi.Put("/:id/approve", absensiCtrl.Approve)
	absensi.Put("/:id/reject", absensiCtrl.Reject)

	aktivitas := api.Group("/aktivitas", authMid.Authenticate)
	aktivitas.Post("", aktivitasCtrl.Create)
	aktivitas.Get("", aktivitasCtrl.FindAll)
	aktivitas.Get("/:id", aktivitasCtrl.FindByID)
	aktivitas.Put("/:id", aktivitasCtrl.Update)
	aktivitas.Delete("/:id", aktivitasCtrl.Delete)
	aktivitas.Post("/:id/approve", aktivitasCtrl.Approve)
	aktivitas.Post("/:id/reject", aktivitasCtrl.Reject)
	aktivitas.Post("/bulk-sync", aktivitasCtrl.BulkSync)

	wo := api.Group("/work-order", authMid.Authenticate)
	wo.Post("", workOrderCtrl.Create)
	wo.Get("", workOrderCtrl.FindAll)
	wo.Get("/my-tasks", workOrderCtrl.MyTasks)
	wo.Get("/:id", workOrderCtrl.FindByID)
	wo.Put("/:id", workOrderCtrl.Update)
	wo.Post("/:id/assign", workOrderCtrl.Assign)
	wo.Post("/:id/unassign", workOrderCtrl.Unassign)
	wo.Put("/:id/progress", workOrderCtrl.UpdateProgress)
	wo.Put("/:id/complete", workOrderCtrl.Complete)
	wo.Put("/:id/cancel", workOrderCtrl.Cancel)

	payroll := api.Group("/payroll", authMid.Authenticate)
	payroll.Post("/preview", penggajianCtrl.Preview)
	payroll.Post("/generate", penggajianCtrl.Generate)
	payroll.Get("", penggajianCtrl.FindAll)
	payroll.Get("/my-salary", penggajianCtrl.MySalary)
	payroll.Get("/:id", penggajianCtrl.FindByID)
	payroll.Put("/:id/approve", penggajianCtrl.Approve)
	payroll.Post("/bulk-approve", penggajianCtrl.BulkApprove)
	payroll.Put("/:id/mark-paid", penggajianCtrl.MarkPaid)
	payroll.Get("/:id/slip", penggajianCtrl.GetSlip)

	peta := api.Group("/peta", authMid.Authenticate)
	peta.Post("/kebun", petaCtrl.CreateKebun)
	peta.Get("/kebun", petaCtrl.GetFull)
	peta.Get("/kebun/:id", petaCtrl.GetKebun)
	peta.Put("/kebun/:id", petaCtrl.UpdateKebun)
	peta.Delete("/kebun/:id", petaCtrl.DeleteKebun)
	peta.Post("/blok", petaCtrl.CreateBlok)
	peta.Put("/blok/:id", petaCtrl.UpdateBlok)
	peta.Get("/full", petaCtrl.GetFull)
	peta.Get("/heatmap", petaCtrl.GetHeatmap)

	notif := api.Group("/notifications", authMid.Authenticate)
	notif.Get("", notifCtrl.FindAll)
	notif.Put("/:id/read", notifCtrl.MarkRead)
	notif.Put("/read-all", notifCtrl.MarkAllRead)
	notif.Delete("/:id", notifCtrl.Delete)
	notif.Post("/broadcast", notifCtrl.Broadcast)

	sync := api.Group("/sync", authMid.Authenticate)
	sync.Post("/push", syncCtrl.Push)
	sync.Get("/pull", syncCtrl.Pull)
	sync.Get("/status", syncCtrl.Status)

	dash := api.Group("/dashboard", authMid.Authenticate)
	dash.Get("/summary", dashboardCtrl.Summary)
	dash.Get("/produktivitas", dashboardCtrl.Produktivitas)
	dash.Get("/absensi-rate", dashboardCtrl.AbsensiRate)
	dash.Get("/aktivitas-chart", dashboardCtrl.AktivitasChart)
	dash.Get("/penggajian-summary", dashboardCtrl.PenggajianSummary)

	export := api.Group("/export", authMid.Authenticate)
	export.Post("/absensi", exportCtrl.ExportAbsensi)
	export.Post("/aktivitas", exportCtrl.ExportAktivitas)
	export.Post("/penggajian", exportCtrl.ExportPenggajian)
	export.Post("/rekap-kehadiran", exportCtrl.ExportRekapKehadiran)
	export.Get("/history", exportCtrl.History)
	export.Get("/download/:job_id", exportCtrl.Download)

	settings := api.Group("/settings", authMid.Authenticate)
	settings.Get("", settingCtrl.GetAll)
	settings.Put("", settingCtrl.Update)
}
