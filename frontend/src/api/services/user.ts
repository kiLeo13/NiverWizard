import apiClient from '../client'

import {
  listUsersResponseSchema,
  userResponseSchema,
  type ListUsersResponse,
  type UserResponse
} from '../schemas/user'
import { queryOptions } from '@tanstack/react-query'

export const userKeys = {
  all: ['users'] as const,
  self: () => [...userKeys.all, 'self'] as const,
  byId: (userId: string) => [...userKeys.all, 'detail', userId] as const,
  search: (query: string) => [...userKeys.all, 'search', query] as const
}

export const userService = {
  getUser: async (userId: string): Promise<UserResponse> => {
    const resp = await apiClient.get(`/users/${userId}`)
    return userResponseSchema.parse(resp.data)
  },

  getSelf: async (): Promise<UserResponse> => {
    const resp = await apiClient.get('/users/me')
    return userResponseSchema.parse(resp.data)
  },

  search: async (query: string, limit?: number, after?: string): Promise<ListUsersResponse> => {
    const resp = await apiClient.get('/users/search', {
      params: {
        query: query || undefined,
        limit: limit,
        after: after
      }
    })
    return listUsersResponseSchema.parse(resp.data)
  }
}

export const userQueries = {
  getById: (userId: string) =>
    queryOptions({
      queryKey: userKeys.byId(userId),
      queryFn: () => userService.getUser(userId)
    }),

  getSelf: () =>
    queryOptions({
      queryKey: userKeys.self(),
      queryFn: userService.getSelf
    }),

  search: (query: string) => queryOptions({
    queryKey: userKeys.search(query),
    queryFn: () => userService.search(query),
    staleTime: 30_000, // 30s
    gcTime: 2 * 60_000 // 2m
  })
}
