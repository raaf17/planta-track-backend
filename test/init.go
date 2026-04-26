package test

import (
	"os"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/raaf17/planta-track-backend/internal/config"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

var (
	app *fiber.App
	v   *viper.Viper
	log *logrus.Logger
)

func TestMain(m *testing.M) {
	os.Setenv("APP_ENV", "test")

	v = config.NewViper()
	log = config.NewLogrus(v)
	app = config.NewApp(v)

	os.Exit(m.Run())
}
