package config

import (
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

func NewMinIO(v *viper.Viper, log *logrus.Logger) *minio.Client {
	client, err := minio.New(v.GetString("minio.endpoint"), &minio.Options{
		Creds:  credentials.NewStaticV4(v.GetString("minio.access_key"), v.GetString("minio.secret_key"), ""),
		Secure: v.GetBool("minio.use_ssl"),
	})
	if err != nil {
		log.Fatalf("failed to connect to minio: %v", err)
	}

	log.Info("minio connected")
	return client
}
