import { z } from 'zod'
import { userResponseSchema } from './user'

export const eventRoleSchema = z.enum(['owner', 'member', 'viewer'])
export const rsvpStatusSchema = z.enum(['pending', 'declined', 'confirmed'])

export const eventMemberResponseSchema = z.object({
  eventId: z.string(),
  userId: z.string(),
  role: eventRoleSchema,
  rsvpStatus: rsvpStatusSchema,
  addedAt: z.iso.datetime(),
  updatedAt: z.iso.datetime()
})

export const eventMemberViewSchema = eventMemberResponseSchema.extend({
  user: userResponseSchema
})

export const listEventMembersResponseSchema = z.object({
  members: z.array(eventMemberViewSchema),
  owner: userResponseSchema
})

export type EventRole = z.infer<typeof eventRoleSchema>
export type RsvpStatus = z.infer<typeof rsvpStatusSchema>
export type EventMemberResponse = z.infer<typeof eventMemberResponseSchema>
export type EventMemberView = z.infer<typeof eventMemberViewSchema>
export type ListEventMembersResponse = z.infer<typeof listEventMembersResponseSchema>
