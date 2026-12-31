import apiClient from '../client'

import { queryOptions, useMutation, useQueryClient } from '@tanstack/react-query'
import {
  eventResponseSchema,
  eventViewSchema,
  listEventAttachmentsResponseSchema,
  listEventsResponseSchema,
  type EventResponse,
  type EventUpdateRequest,
  type EventView,
  type ListEventAttachmentsResponse,
  type ListEventsResponse
} from '../schemas/event'

type GetGalleryParams = {
  namespace: string
  eventSlug: string
  limit?: number
  afterId?: string
}

type UpdateEventParams = {
  namespace: string
  slug: string
  changes: EventUpdateRequest
}

export const eventKeys = {
  all: ['events'] as const,
  byNamespace: (namespace: string) => [...eventKeys.all, namespace] as const,
  list: (namespace: string) => [...eventKeys.byNamespace(namespace), 'list'] as const,
  detail: (namespace: string, eventSlug: string) =>
    [...eventKeys.byNamespace(namespace), 'detail', eventSlug] as const
}

export const eventService = {
  getEvent: async (namespace: string, eventSlug: string): Promise<EventView> => {
    const resp = await apiClient.get(`/namespaces/${namespace}/events/${eventSlug}`)
    return eventViewSchema.parse(resp.data)
  },

  getEventsByNamespace: async (namespace: string): Promise<ListEventsResponse> => {
    const resp = await apiClient.get(`/namespaces/${namespace}/events`)
    return listEventsResponseSchema.parse(resp.data)
  },

  modifyEvent: async ({ namespace, slug, changes }: UpdateEventParams): Promise<EventResponse> => {
    const resp = await apiClient.patch(`/namespaces/${namespace}/events/${slug}`, changes)
    return eventResponseSchema.parse(resp.data)
  },

  getGallery: async (params: GetGalleryParams): Promise<ListEventAttachmentsResponse> => {
    const resp = await apiClient.get(
      `/namespaces/${params.namespace}/events/${params.eventSlug}/attachments`,
      {
        params: {
          limit: params.limit,
          after: params.afterId
        }
      }
    )
    return listEventAttachmentsResponseSchema.parse(resp.data)
  }
}

export const eventQueries = {
  detail: (namespace: string, eventSlug: string) =>
    queryOptions({
      queryKey: eventKeys.detail(namespace, eventSlug),
      queryFn: () => eventService.getEvent(namespace, eventSlug)
    }),

  listByNamespace: (namespace: string) =>
    queryOptions({
      queryKey: eventKeys.list(namespace),
      queryFn: () => eventService.getEventsByNamespace(namespace)
    })
}

export const useModifyEvent = () => {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (params: UpdateEventParams) => eventService.modifyEvent(params),
    onSuccess: (upd, vars) => {
      if (upd.slug !== vars.slug) {
        // User edited the slug itself... WHY?
        queryClient.removeQueries({
          queryKey: eventKeys.detail(vars.namespace, vars.slug)
        })
      } else {
        queryClient.invalidateQueries({
          queryKey: eventKeys.detail(vars.namespace, vars.slug)
        })
      }

      queryClient.invalidateQueries({
        queryKey: eventKeys.list(vars.namespace)
      })
    }
  })
}
