package main

import (
	"github.com/raaf17/planta-track-backend/internal/config"
)

func main() {
	viperCfg := config.NewViper()
	log := config.NewLogrus(viperCfg)

	app := config.NewApp(viperCfg)

	log.Infof("starting %s on port %d", viperCfg.GetString("app.name"), viperCfg.GetInt("app.port"))

	err := app.Listen(":" + viperCfg.GetString("app.port"))
	if err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
