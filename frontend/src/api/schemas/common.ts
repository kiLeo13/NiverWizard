import type { JSONContent } from '@tiptap/core'

import { z } from 'zod'

export const exifStatusSchema = z.enum(['unavailable', 'pending', 'done', 'failed'])

export const richTextDocSchema = z.custom<JSONContent>()

export const voidSchema = z
  .undefined()
  .or(z.null())
  .or(z.literal(''))
  .transform(() => undefined)

export const attachmentSchema = z.object({
  id: z.string(),
  name: z.string(),
  authorId: z.string(),
  url: z.url(),
  sizeBytes: z.bigint(),
  exifStatus: exifStatusSchema,
  uploadedAt: z.iso.datetime()
})

export const exifSchema = z.object({
  cameraMake: z.string(),
  cameraModel: z.string(),
  lensModel: z.string(),
  focalLength: z.float64(),
  aperture: z.float64(),
  shutterSpeed: z.string(),
  iso: z.int(),
  takenAt: z.iso.datetime()
})

export type Void = z.infer<typeof voidSchema>

export type Attachment = z.infer<typeof attachmentSchema>
export type Exif = z.infer<typeof exifSchema>
