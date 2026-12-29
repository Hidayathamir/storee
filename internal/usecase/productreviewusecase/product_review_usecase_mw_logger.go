package productreviewusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ ProductReviewUsecase = &ProductReviewUsecaseMwLogger{}

type ProductReviewUsecaseMwLogger struct {
	Next ProductReviewUsecase
}

func NewProductReviewUsecaseMwLogger(next ProductReviewUsecase) *ProductReviewUsecaseMwLogger {
	return &ProductReviewUsecaseMwLogger{
		Next: next,
	}
}

func (u *ProductReviewUsecaseMwLogger) Create(ctx context.Context, req dto.CreateProductReviewRequest) (dto.ProductReviewResponse, error) {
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

func (u *ProductReviewUsecaseMwLogger) Update(ctx context.Context, req dto.UpdateProductReviewRequest) (dto.ProductReviewResponse, error) {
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

func (u *ProductReviewUsecaseMwLogger) Delete(ctx context.Context, req dto.DeleteProductReviewRequest) error {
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

func (u *ProductReviewUsecaseMwLogger) ListByProduct(ctx context.Context, req dto.ListProductReviewsRequest) (dto.ListProductReviewsResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.ListByProduct(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}

func (u *ProductReviewUsecaseMwLogger) GetSummary(ctx context.Context, req dto.GetProductReviewSummaryRequest) (dto.ProductReviewSummaryResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.GetSummary(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}

func (u *ProductReviewUsecaseMwLogger) AddPhoto(ctx context.Context, req dto.AddReviewPhotoRequest) (dto.ProductReviewResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.AddPhoto(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"reviewID": req.ReviewID,
		"count":    len(req.Data),
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}

func (u *ProductReviewUsecaseMwLogger) DeletePhoto(ctx context.Context, req dto.DeleteReviewPhotoRequest) (dto.ProductReviewResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.DeletePhoto(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}

func (u *ProductReviewUsecaseMwLogger) Reply(ctx context.Context, req dto.ReplyToReviewRequest) (dto.ProductReviewResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.Reply(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}

func (u *ProductReviewUsecaseMwLogger) ListBySeller(ctx context.Context, req dto.ListSellerReviewsRequest) (dto.ListProductReviewsResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.ListBySeller(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"req":   req,
		"count": len(res.Items),
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}

func (u *ProductReviewUsecaseMwLogger) GetMine(ctx context.Context, req dto.GetMyReviewRequest) (dto.MyReviewResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.GetMine(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"req":        req,
		"can_review": res.CanReview,
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}
