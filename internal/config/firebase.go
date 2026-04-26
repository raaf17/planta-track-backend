package config

import (
	"context"

	firebase "firebase.google.com/go/v4"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"google.golang.org/api/option"
)

func NewFirebase(v *viper.Viper, log *logrus.Logger) *firebase.App {
	opt := option.WithCredentialsFile(v.GetString("firebase.credentials_file"))
	app, err := firebase.NewApp(context.Background(), nil, opt)
	if err != nil {
		log.Fatalf("failed to initialize firebase: %v", err)
	}

	log.Info("firebase initialized")
	return app
}
