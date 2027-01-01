import { z } from 'zod'
import { attachmentSchema, exifSchema, richTextDocSchema } from './common'
import { placeSchema } from './location'

// ---------- API Contracts ----------
export const OVERVIEW_MAX_LENGTH = 50_000

export const eventLocationResponseSchema = placeSchema.extend({
  embedUrl: z.string(),
  mapsUrl: z.string()
})

export const galleryStorageSchema = z.object({
  usedBytes: z.coerce.bigint(),
  maxBytes: z.coerce.bigint()
})

export const galleryStatusSchema = z.object({
  count: z.int(),
  storage: galleryStorageSchema.optional()
})

export const eventResponseSchema = z.object({
  id: z.string(),
  ownerId: z.string(),
  slug: z.string(),
  name: z.string(),
  overview: richTextDocSchema.nullable(),
  playlistUrl: z.string().nullable(),
  isDraft: z.boolean().optional(),
  allowsUploads: z.boolean(),
  startsAt: z.iso.datetime(),
  createdAt: z.iso.datetime(),
  updatedAt: z.iso.datetime(),

  location: eventLocationResponseSchema.nullable()
})

export const eventViewSchema = eventResponseSchema.extend({
  galleryStatus: galleryStatusSchema
})

export const eventUpdateRequestSchema = z.object({
  slug: z.string().optional(),
  name: z.string().optional(),
  isDraft: z.boolean().optional(),
  playlistUrl: z.string().optional(),
  allowsUploads: z.boolean().optional(),
  startsAt: z.iso.datetime().optional(),
  location: placeSchema.optional(),
  overview: richTextDocSchema.nullable().optional()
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
export type EventView = z.infer<typeof eventViewSchema>
export type GalleryStorage = z.infer<typeof galleryStorageSchema>
export type GalleryStatus = z.infer<typeof galleryStatusSchema>
export type EventUpdateRequest = z.infer<typeof eventUpdateRequestSchema>
export type EventSummaryResponse = z.infer<typeof eventSummaryResponseSchema>
export type EventLocationResponse = z.infer<typeof eventLocationResponseSchema>
export type ListEventsResponse = z.infer<typeof listEventsResponseSchema>
export type EventAttachment = z.infer<typeof eventAttachmentSchema>
export type ListEventAttachmentsResponse = z.infer<typeof listEventAttachmentsResponseSchema>
