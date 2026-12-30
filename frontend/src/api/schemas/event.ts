import { z } from 'zod'
import { attachmentSchema, exifSchema } from './common'
import { placeSchema } from './location'

// ---------- API Contracts ----------
export const OVERVIEW_MAX_LENGTH = 50_000

export const eventLocationResponseSchema = placeSchema.extend({
  embedUrl: z.string(),
  mapsUrl: z.string()
})

export const eventResponseSchema = z.object({
  id: z.string(),
  ownerId: z.string(),
  slug: z.string(),
  name: z.string(),
  overview: z.json(),
  playlistUrl: z.string().nullable(),
  isDraft: z.boolean().optional(),
  maxStorageBytes: z.bigint().optional(),
  startsAt: z.iso.datetime(),
  createdAt: z.iso.datetime(),
  updatedAt: z.iso.datetime(),

  location: eventLocationResponseSchema.nullable()
})

export const eventSummaryResponseSchema = eventResponseSchema.pick({
  id: true,
  slug: true,
  name: true,
  isDraft: true,
  startsAt: true
})

export const listEventsResponseSchema = z.object({
  events: z.array(eventSummaryResponseSchema),
  hasMore: z.boolean()
})

export const eventAttachmentSchema = attachmentSchema.extend({
  exif: exifSchema
})

export const listEventAttachmentsResponseSchema = z.object({
  attachments: z.array(eventAttachmentSchema),
  hasMore: z.boolean()
})

// ---------- Type Exports ----------
export type EventResponse = z.infer<typeof eventResponseSchema>
export type EventSummaryResponse = z.infer<typeof eventSummaryResponseSchema>
export type ListEventsResponse = z.infer<typeof listEventsResponseSchema>
export type EventAttachment = z.infer<typeof eventAttachmentSchema>
export type ListEventAttachmentsResponse = z.infer<typeof listEventAttachmentsResponseSchema>
