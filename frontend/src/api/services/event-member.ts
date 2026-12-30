import apiClient from '../client'

import { eventKeys } from './event'
import { queryOptions } from '@tanstack/react-query'
import { voidSchema } from '../schemas/common'
import {
  eventMemberResponseSchema,
  listEventMembersResponseSchema,
  type EventMemberResponse,
  type ListEventMembersResponse,
  type RsvpStatus
} from '../schemas/event-member'

export const eventMemberKeys = {
  list: (namespace: string, eventSlug: string) =>
    [...eventKeys.detail(namespace, eventSlug), 'members'] as const
}

type SelfPatchRequest = {
  namespace: string
  eventSlug: string
  changes: {
    rsvpStatus: Exclude<RsvpStatus, 'pending'>
  }
}

export const eventMemberService = {
  addMember: async (namespace: string, eventSlug: string, memberId: string): Promise<void> => {
    const resp = await apiClient.put(
      `/namespaces/${namespace}/events/${eventSlug}/members/${memberId}`
    )
    return voidSchema.parse(resp.data)
  },

  removeMember: async (namespace: string, eventSlug: string, memberId: string): Promise<void> => {
    const resp = await apiClient.delete(
      `/namespaces/${namespace}/events/${eventSlug}/members/${memberId}`
    )
    return voidSchema.parse(resp.data)
  },

  patchMe: async (req: SelfPatchRequest): Promise<EventMemberResponse> => {
    const resp = await apiClient.patch(
      `/namespaces/${req.namespace}/events/${req.eventSlug}/members/me`,
      req.changes
    )
    return eventMemberResponseSchema.parse(resp.data)
  },

  getMembers: async (namespace: string, eventSlug: string): Promise<ListEventMembersResponse> => {
    const resp = await apiClient.get(`/namespaces/${namespace}/events/${eventSlug}/members`)
    return listEventMembersResponseSchema.parse(resp.data)
  }
}

export const eventMemberQueries = {
  listByEvent: (namespace: string, eventSlug: string) =>
    queryOptions({
      queryKey: eventMemberKeys.list(namespace, eventSlug),
      queryFn: () => eventMemberService.getMembers(namespace, eventSlug)
    })
}
