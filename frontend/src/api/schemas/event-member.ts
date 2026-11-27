import { z } from 'zod'
import { userResponseSchema } from './user'

export const eventRoleSchema = z.enum(['owner', 'organizer', 'member', 'viewer'])
export const rsvpStatusSchema = z.enum(['pending', 'declined', 'confirmed'])

export const eventMemberResponseSchema = z.object({
  role: eventRoleSchema,
  rsvpStatus: rsvpStatusSchema,
  addedAt: z.iso.datetime(),
  user: userResponseSchema
})

export const listEventMemberResponseSchema = z.object({
  members: z.array(eventMemberResponseSchema),
  owner: userResponseSchema
})

export type EventRole = z.infer<typeof eventRoleSchema>
export type RsvpStatus = z.infer<typeof rsvpStatusSchema>
export type EventMemberResponse = z.infer<typeof eventMemberResponseSchema>
export type ListEventMemberResponse = z.infer<typeof listEventMemberResponseSchema>
