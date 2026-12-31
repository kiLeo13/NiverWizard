package mysql

import (
	"fmt"
	"niverwizard/internal/domain/user"
	"time"

	appevent "niverwizard/internal/app/appevent"
	"niverwizard/internal/domain/event"
)

type eventMemberModel struct {
	ID         int              `gorm:"column:id;primary_key"`
	EventID    int64            `gorm:"column:event_id"`
	UserID     int64            `gorm:"column:user_id"`
	Role       event.Role       `gorm:"column:role"`
	RSVPStatus event.RSVPStatus `gorm:"column:rsvp_status"`
	AddedAt    int64            `gorm:"column:added_at"`
	UpdatedAt  int64            `gorm:"column:updated_at"`

	User *UserModel `gorm:"foreignKey:UserID;references:ID"`
}

func (*eventMemberModel) TableName() string {
	return "event_members"
}

func (m *eventMemberModel) toDomain() *event.Member {
	if m == nil {
		return nil
	}

	return &event.Member{
		EventID:    m.EventID,
		UserID:     m.UserID,
		Role:       m.Role,
		RSVPStatus: m.RSVPStatus,
		AddedAt:    time.UnixMilli(m.AddedAt).UTC(),
	}
}

func fromEventMemberDomain(m *event.Member) *eventMemberModel {
	if m == nil {
		return nil
	}

	return &eventMemberModel{
		EventID:    m.EventID,
		UserID:     m.UserID,
		Role:       m.Role,
		RSVPStatus: m.RSVPStatus,
		AddedAt:    m.AddedAt.UTC().UnixMilli(),
	}
}

func (m *eventMemberModel) toMemberListView() (*appevent.MemberView, error) {
	if m.User == nil {
		return nil, fmt.Errorf("event member %d has no preloaded user", m.ID)
	}

	return &appevent.MemberView{
		Member: &event.Member{
			EventID:    m.EventID,
			UserID:     m.UserID,
			Role:       m.Role,
			RSVPStatus: m.RSVPStatus,
			AddedAt:    time.UnixMilli(m.AddedAt).UTC(),
			UpdatedAt:  time.UnixMilli(m.UpdatedAt).UTC(),
		},
		User: toMemberListUserView(m.User),
	}, nil
}

func toMemberListUserView(m *UserModel) *user.User {
	return &user.User{
		ID:          m.ID,
		Bio:         m.Bio,
		Username:    m.Username,
		DisplayName: m.DisplayName,
		CreatedAt:   time.Unix(m.CreatedAt, 0).UTC(),
		UpdatedAt:   time.Unix(m.UpdatedAt, 0).UTC(),
	}
}
