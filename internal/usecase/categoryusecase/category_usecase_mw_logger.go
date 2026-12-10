package categoryusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ CategoryUsecase = &CategoryUsecaseMwLogger{}

type CategoryUsecaseMwLogger struct {
	Next CategoryUsecase
}

func NewCategoryUsecaseMwLogger(next CategoryUsecase) *CategoryUsecaseMwLogger {
	return &CategoryUsecaseMwLogger{
		Next: next,
	}
}

func (u *CategoryUsecaseMwLogger) Create(ctx context.Context, req dto.CreateCategoryRequest) (dto.CategoryResponse, error) {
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

func (u *CategoryUsecaseMwLogger) Update(ctx context.Context, req dto.UpdateCategoryRequest) (dto.CategoryResponse, error) {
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

func (u *CategoryUsecaseMwLogger) Delete(ctx context.Context, req dto.DeleteCategoryRequest) error {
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

func (u *CategoryUsecaseMwLogger) GetByID(ctx context.Context, req dto.GetCategoryRequest) (dto.CategoryResponse, error) {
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

func (u *CategoryUsecaseMwLogger) Tree(ctx context.Context) ([]dto.CategoryResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.Tree(ctx)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}
