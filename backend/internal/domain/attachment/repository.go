package attachment

import "context"

type Repository interface {
	Create(ctx context.Context, a *Attachment) (*Attachment, error)
	FindByID(ctx context.Context, id int64) (*Attachment, error)
	Update(ctx context.Context, a *Attachment) error
	ListPendingExif(ctx context.Context, limit int) ([]*Attachment, error)
	Delete(ctx context.Context, id int64) error
}
