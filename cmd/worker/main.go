package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/raaf17/planta-track-backend/internal/config"
	"github.com/robfig/cron/v3"
)

func main() {
	viperCfg := config.NewViper()
	worker := config.NewWorker(viperCfg)

	worker.NotifConsumer.Consume()
	worker.ExportConsumer.Consume()
	worker.SyncConsumer.Consume()

	c := cron.New()

	c.AddFunc(viperCfg.GetString("cron.work_order_reminder"), func() {
		worker.WorkOrderUC.SendDeadlineReminders(context.Background())
	})
	c.AddFunc(viperCfg.GetString("cron.gps_aggregation"), func() {
		worker.TrackerRepo.AggregateDaily(context.Background())
	})
	c.AddFunc(viperCfg.GetString("cron.export_cleanup"), func() {
		worker.ExportConsumer.CleanupOldFiles(context.Background())
	})

	c.Start()
	worker.Log.Info("worker started — consumers running, cron scheduled")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	worker.Log.Info("worker shutting down gracefully...")
	c.Stop()
	worker.Log.Info("worker stopped")
}
