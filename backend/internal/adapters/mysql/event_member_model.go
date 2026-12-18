package mysql

import (
	"time"

	"niverwizard/internal/domain/event"
	"niverwizard/internal/domain/user"
)

type eventMemberModel struct {
	ID         int              `gorm:"column:id;primary_key"`
	EventID    int64            `gorm:"column:event_id"`
	UserID     int64            `gorm:"column:user_id"`
	Role       event.Role       `gorm:"column:role"`
	RSVPStatus event.RSVPStatus `gorm:"column:rsvp_status"`
	AddedAt    int64            `gorm:"column:added_at"`

	User *UserModel `gorm:"foreignKey:UserID;references:ID"`
}

func (*eventMemberModel) TableName() string {
	return "event_members"
}

func (m *eventMemberModel) toDomain() *event.Member {
	if m == nil {
		return nil
	}

	var memberUser *user.User
	if m.User != nil {
		memberUser = m.User.toDomain()
	}

	return &event.Member{
		Role:       m.Role,
		RSVPStatus: m.RSVPStatus,
		AddedAt:    time.UnixMilli(m.AddedAt).UTC(),
		User:       memberUser,
	}
}

func fromEventMemberDomain(eventID int64, member *event.Member) *eventMemberModel {
	if member == nil {
		return nil
	}

	model := &eventMemberModel{
		EventID:    eventID,
		Role:       member.Role,
		RSVPStatus: member.RSVPStatus,
		AddedAt:    member.AddedAt.UTC().UnixMilli(),
	}
	if member.User != nil {
		model.UserID = member.User.ID
	}
	return model
}
