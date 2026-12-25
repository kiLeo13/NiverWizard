import { z } from 'zod'

export const signupRequestSchema = z.object({
  username: z.string(),
  displayName: z.string(),
  password: z.string().min(8).max(64)
})

export const loginRequestSchema = z.object({
  username: z.string(),
  password: z.string()
})

export const loginResponseSchema = z.object({
  id: z.string(),
  userId: z.string(),
  token: z.string(),
  durationMins: z.int(),
  hardExpAt: z.iso.datetime(),
  createdAt: z.iso.datetime()
})

export type SignupRequest = z.infer<typeof signupRequestSchema>

export type LoginRequest = z.infer<typeof loginRequestSchema>
export type LoginResponse = z.infer<typeof loginResponseSchema>
