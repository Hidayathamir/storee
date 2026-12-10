package storyusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ StoryUsecase = &StoryUsecaseMwLogger{}

type StoryUsecaseMwLogger struct {
	Next StoryUsecase
}

func NewStoryUsecaseMwLogger(next StoryUsecase) *StoryUsecaseMwLogger {
	return &StoryUsecaseMwLogger{
		Next: next,
	}
}

func (u *StoryUsecaseMwLogger) Create(ctx context.Context, req dto.CreateStoryRequest) (dto.StoryResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.Create(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *StoryUsecaseMwLogger) List(ctx context.Context) (dto.StoriesResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.List(ctx)
	telemetry.RecordError(span, err)

	logkit.LogMw(ctx, logrus.Fields{}, err)

	return res, err
}

func (u *StoryUsecaseMwLogger) GetByUserID(ctx context.Context, req dto.GetUserStoriesRequest) (dto.UserStoriesResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.GetByUserID(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *StoryUsecaseMwLogger) MarkSeen(ctx context.Context, req dto.MarkStorySeenRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.MarkSeen(ctx, req)

	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (u *StoryUsecaseMwLogger) GetViewers(ctx context.Context, req dto.StoryViewersRequest) (dto.StoryViewersResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.GetViewers(ctx, req)

	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}

func (u *StoryUsecaseMwLogger) Delete(ctx context.Context, req dto.DeleteStoryRequest) error {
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
