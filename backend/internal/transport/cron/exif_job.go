package cron

import (
	"context"
	appatt "niverwizard/internal/app/attachment"
)

const exifBatchSize = 25

func NewExifJob(uc *appatt.ExtractExifUseCase) *Job {
	return &Job{
		Name:     "attachment.extract_exif",
		Schedule: EveryMinute(),
		Run: func(ctx context.Context) error {
			return uc.Execute(ctx, exifBatchSize)
		},
	}
}
