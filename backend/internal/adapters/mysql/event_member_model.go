package mysql

import (
	"time"

	"niverwizard/internal/domain/event"
)

type eventMemberModel struct {
	ID         int              `gorm:"column:id;primary_key"`
	EventID    int64            `gorm:"column:event_id"`
	UserID     int64            `gorm:"column:user_id"`
	Role       event.Role       `gorm:"column:role"`
	RSVPStatus event.RSVPStatus `gorm:"column:rsvp_status"`
	AddedAt    int64            `gorm:"column:added_at"`

	User *UserModel `gorm:"foreignKey:MemberID;references:ID"`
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
