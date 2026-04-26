package controller

import (
	"github.com/gofiber/fiber/v2"
	"github.com/raaf17/planta-track-backend/internal/model"
	"github.com/raaf17/planta-track-backend/internal/usecase"
	"github.com/sirupsen/logrus"
)

type UploadController struct {
	UploadUseCase usecase.UploadUseCase
	Log           *logrus.Logger
}

func NewUploadController(uc usecase.UploadUseCase, log *logrus.Logger) *UploadController {
	return &UploadController{UploadUseCase: uc, Log: log}
}

// @Summary Upload gambar
// @Tags Upload
// @Accept multipart/form-data
// @Param file formData file true "File gambar"
// @Router /api/v1/upload/image [post]
func (c *UploadController) UploadImage(ctx *fiber.Ctx) error {
	file, err := ctx.FormFile("file")
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: "file tidak ditemukan"})
	}
	f, err := file.Open()
	if err != nil {
		return fiber.ErrBadRequest
	}
	defer f.Close()

	data := make([]byte, file.Size)
	if _, err := f.Read(data); err != nil {
		return fiber.ErrBadRequest
	}

	bucket := ctx.Query("bucket", "kebun-photos")
	resp, err := c.UploadUseCase.UploadImage(ctx.Context(), data, file.Filename, bucket)
	if err != nil {
		c.Log.WithError(err).Error("upload image failed")
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.Status(fiber.StatusCreated).JSON(model.WebResponse[*model.UploadImageResponse]{Data: resp})
}

// @Summary Upload dokumen
// @Tags Upload
// @Router /api/v1/upload/document [post]
func (c *UploadController) UploadDocument(ctx *fiber.Ctx) error {
	file, err := ctx.FormFile("file")
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: "file tidak ditemukan"})
	}
	f, err := file.Open()
	if err != nil {
		return fiber.ErrBadRequest
	}
	defer f.Close()
	data := make([]byte, file.Size)
	if _, err := f.Read(data); err != nil {
		return fiber.ErrBadRequest
	}
	bucket := ctx.Query("bucket", "kebun-documents")
	resp, err := c.UploadUseCase.UploadDocument(ctx.Context(), data, file.Filename, bucket)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.Status(fiber.StatusCreated).JSON(model.WebResponse[*model.UploadImageResponse]{Data: resp})
}

// @Summary Get signed URL
// @Tags Upload
// @Router /api/v1/upload/signed-url/:key [get]
func (c *UploadController) GetSignedURL(ctx *fiber.Ctx) error {
	key := ctx.Params("key")
	resp, err := c.UploadUseCase.GetSignedURL(ctx.Context(), key)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[*model.SignedURLResponse]{Data: resp})
}

// @Summary Hapus file
// @Tags Upload
// @Router /api/v1/upload/:key [delete]
func (c *UploadController) Delete(ctx *fiber.Ctx) error {
	key := ctx.Params("*")
	if err := c.UploadUseCase.Delete(ctx.Context(), key); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[any]{Data: "file dihapus"})
}
