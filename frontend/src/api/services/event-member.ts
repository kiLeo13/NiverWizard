import apiClient from '../client'

import { eventKeys } from './event'
import { queryOptions } from '@tanstack/react-query'
import {
  listEventMemberResponseSchema,
  type ListEventMemberResponse
} from '../schemas/event-member'

export const eventMemberKeys = {
  list: (namespace: string, eventSlug: string) =>
    [...eventKeys.detail(namespace, eventSlug), 'members'] as const
}

export const eventMemberService = {
  getMembers: async (namespace: string, eventSlug: string): Promise<ListEventMemberResponse> => {
    const resp = await apiClient.get(`/namespaces/${namespace}/events/${eventSlug}/members`)
    return listEventMemberResponseSchema.parse(resp.data)
  }
}

export const eventMemberQueries = {
  listByEvent: (namespace: string, eventSlug: string) =>
    queryOptions({
      queryKey: eventMemberKeys.list(namespace, eventSlug),
      queryFn: () => eventMemberService.getMembers(namespace, eventSlug)
    })
}
