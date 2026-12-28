package productusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ ProductUsecase = &ProductUsecaseMwLogger{}

type ProductUsecaseMwLogger struct {
	Next ProductUsecase
}

func NewProductUsecaseMwLogger(next ProductUsecase) *ProductUsecaseMwLogger {
	return &ProductUsecaseMwLogger{
		Next: next,
	}
}

func (u *ProductUsecaseMwLogger) Create(ctx context.Context, req dto.CreateProductRequest) (dto.ProductResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.Create(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *ProductUsecaseMwLogger) Update(ctx context.Context, req dto.UpdateProductRequest) (dto.ProductResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.Update(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *ProductUsecaseMwLogger) Delete(ctx context.Context, req dto.DeleteProductRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.Delete(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (u *ProductUsecaseMwLogger) GetByID(ctx context.Context, req dto.GetProductRequest) (dto.ProductResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.GetByID(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *ProductUsecaseMwLogger) List(ctx context.Context, req dto.ListProductsRequest) (dto.ListProductsResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.List(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *ProductUsecaseMwLogger) DeleteImage(ctx context.Context, req dto.DeleteProductImageRequest) (dto.ProductResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.DeleteImage(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"product_id": req.ProductID,
		"seller_id":  req.Actor.UserID,
		"image_id":   req.ImageID,
		"image_url":  req.ImageURL,
		"selector":   req.Selector,
		"res":        res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *ProductUsecaseMwLogger) UploadImage(ctx context.Context, req dto.UploadProductImageRequest) (dto.ProductResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.UploadImage(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"product_id":   req.ProductID,
		"filename":     req.Filename,
		"content_type": req.ContentType,
		"size":         req.Size,
		"res":          res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}
