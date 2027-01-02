import z from 'zod'

export const addressSchema = z.object({
  city: z.string(),
  state: z.string(),
  street: z.string(),
  neighborhood: z.string(),
  number: z.string(),
  zipCode: z.string()
})

export const placeSchema = z.object({
  name: z.string(),
  address: addressSchema,
  latitude: z.float64().optional(),
  longitude: z.float64().optional(),
  placeId: z.string().optional(),
  mapsCid: z.string().optional(),
  isSensitive: z.boolean().optional()
})

export const listPlaceResponseSchema = z.object({
  places: z.array(placeSchema)
})

export type Address = z.infer<typeof addressSchema>
export type Place = z.infer<typeof placeSchema>
export type ListPlaceResponse = z.infer<typeof listPlaceResponseSchema>
