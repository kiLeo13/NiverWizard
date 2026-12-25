import { queryOptions } from '@tanstack/react-query'
import apiClient from '../client'

import {
  addressSchema,
  listPlaceResponseSchema,
  type Address,
  type ListPlaceResponse
} from '../schemas/location'

export const locationKeys = {
  all: ['locations'] as const,
  bySearch: (query: string) => [...locationKeys.all, 'search', query] as const,
  byZipCode: (cep: string) => [...locationKeys.all, 'zipcode', cep]
}

type SearchPlaceRequest = {
  query: string
  limit?: number
}

export const locationService = {
  searchPlace: async (req: SearchPlaceRequest): Promise<ListPlaceResponse> => {
    const resp = await apiClient.get('/locations/search', {
      params: {
        q: req.query,
        limit: req.limit
      }
    })
    return listPlaceResponseSchema.parse(resp.data)
  },

  zipCodeLookup: async (zipCode: string): Promise<Address> => {
    const resp = await apiClient.get(`/locations/cep/${zipCode}`)
    return addressSchema.parse(resp.data)
  }
}

export const eventQueries = {
  bySearch: (req: SearchPlaceRequest) =>
    queryOptions({
      queryKey: locationKeys.bySearch(req.query),
      queryFn: () => locationService.searchPlace(req)
    }),

  byZipCode: (zipCode: string) =>
    queryOptions({
      queryKey: locationKeys.byZipCode(zipCode),
      queryFn: () => locationService.zipCodeLookup(zipCode)
    })
}
