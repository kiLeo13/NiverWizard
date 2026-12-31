package appevent

import (
	"context"
	"fmt"
	domainevent "niverwizard/internal/domain/event"
	domainuser "niverwizard/internal/domain/user"
)

type ListMembersInput struct {
	Namespace   string
	EventSlug   string
	RequesterID int64
}

type MemberView struct {
	*domainevent.Member
	User *domainuser.User
}

type MemberListView struct {
	Members []*MemberView
	Owner   *domainuser.User
}

type MemberListReader interface {
	ListMembers(ctx context.Context, eventID int64) ([]*MemberView, error)
}

type ListMembersUseCase struct {
	reader    MemberListReader
	eventRepo domainevent.Repository
	userRepo  domainuser.Repository
}

func NewListMembersUseCase(
	eventRepo domainevent.Repository,
	reader MemberListReader,
	userRepo domainuser.Repository,
) *ListMembersUseCase {
	return &ListMembersUseCase{eventRepo: eventRepo, reader: reader, userRepo: userRepo}
}

func (uc *ListMembersUseCase) Execute(ctx context.Context, params *ListMembersInput) (*MemberListView, error) {
	owner, err := uc.userRepo.FindByUsername(ctx, params.Namespace)
	if err != nil {
		return nil, fmt.Errorf("find event namespace: %w", err)
	}

	ev, err := uc.eventRepo.FindByOwnerAndSlug(ctx, owner.ID, params.EventSlug)
	if err != nil {
		return nil, fmt.Errorf("find event by owner and slug: %w", err)
	}

	if err := uc.checkMembership(ctx, params.RequesterID, ev); err != nil {
		return nil, fmt.Errorf("check event membership: %w", err)
	}

	members, err := uc.reader.ListMembers(ctx, ev.ID)
	if err != nil {
		return nil, fmt.Errorf("list event members: %w", err)
	}

	return &MemberListView{
		Members: members,
		Owner:   owner,
	}, nil
}

func (uc *ListMembersUseCase) checkMembership(ctx context.Context, requesterID int64, ev *domainevent.Event) error {
	if requesterID == ev.OwnerID {
		return nil
	}

	isMember, err := uc.eventRepo.ExistsEventMember(ctx, ev.ID, requesterID)
	if err != nil {
		return err
	}
	if !isMember {
		return domainevent.ErrNotFound
	}
	return nil
}
