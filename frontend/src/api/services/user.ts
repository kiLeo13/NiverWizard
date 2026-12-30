import apiClient from '../client'

import {
  listUsersResponseSchema,
  userResponseSchema,
  type ListUsersResponse,
  type UserResponse
} from '../schemas/user'
import { queryOptions } from '@tanstack/react-query'

export type UserSearchParams = {
  query?: string
  limit?: number
  after?: string
}

export const userKeys = {
  all: ['users'] as const,
  self: () => [...userKeys.all, 'self'] as const,
  details: () => [...userKeys.all, 'detail'] as const,
  byId: (userId: string) => [...userKeys.details(), 'id', userId] as const,
  byUsername: (username: string) =>
    [...userKeys.details(), 'username', username.toLowerCase()] as const,
  lists: () => [...userKeys.all, 'list'] as const,
  search: (params: UserSearchParams) => [...userKeys.lists(), 'search', params] as const
}

export const userService = {
  getById: async (userId: string): Promise<UserResponse> => {
    const resp = await apiClient.get(`/users/${encodeURIComponent(userId)}`)
    return userResponseSchema.parse(resp.data)
  },

  getByUsername: async (username: string): Promise<UserResponse> => {
    const resp = await apiClient.get(`/users/by-username/${encodeURIComponent(username)}`)
    return userResponseSchema.parse(resp.data)
  },

  getSelf: async (): Promise<UserResponse> => {
    const resp = await apiClient.get('/users/me')
    return userResponseSchema.parse(resp.data)
  },

  search: async ({ query, limit, after }: UserSearchParams): Promise<ListUsersResponse> => {
    const resp = await apiClient.get('/users', {
      params: {
        q: query || undefined,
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
      queryFn: () => userService.getById(userId)
    }),

  getByUsername: (username: string) =>
    queryOptions({
      queryKey: userKeys.byUsername(username),
      queryFn: async ({ client }) => {
        const user = await userService.getByUsername(username)
        client.setQueryData(userKeys.byId(user.id), user)
        return user
      },
      staleTime: 30_000,
      gcTime: 30_000
    }),

  getSelf: () =>
    queryOptions({
      queryKey: userKeys.self(),
      queryFn: async ({ client }) => {
        const user = await userService.getSelf()
        client.setQueryData(userKeys.byId(user.id), user)
        return user
      }
    }),

  search: (params: UserSearchParams) =>
    queryOptions({
      queryKey: userKeys.search(params),
      queryFn: () => userService.search(params),
      staleTime: 30_000, // 30s
      gcTime: 30_000 // 30s
    })
}
