import type { ListEventMembersResponse } from '@/api/schemas/event-member'

import { mockUsers } from './users'
import { expectDefined } from '@/utils/assertions'
import { createMockMembers } from './mock-factories'

// EventSlug -> Member list
export const mockEventMembers: Record<string, ListEventMembersResponse> = {
  // Niver 2026 - Maria
  '2026': {
    members: createMockMembers('1', 5, 1),
    owner: expectDefined(
      mockUsers.find((u) => u.id === '2'),
      'User for ID 2 (owner of event ID 1) was not found'
    )
  },

  // Halloween Casita - João
  halloween2025: {
    members: createMockMembers('2', 18, 20),
    owner: expectDefined(
      mockUsers.find((u) => u.id === '1'),
      'User for ID 1 (owner of event ID 2) was not found'
    )
  },

  // Méqui 1000 - João
  mequi1000: {
    members: createMockMembers('3', 3, 50),
    owner: expectDefined(
      mockUsers.find((u) => u.id === '1'),
      'User for ID 1 (owner of event ID 3) was not found'
    )
  },

  // Les Présidents - Alex
  lespresidents: {
    members: createMockMembers('4', 12, 60),
    owner: expectDefined(
      mockUsers.find((u) => u.id === '4'),
      'User for ID 4 (owner of event ID 4) was not found'
    )
  },

  // Nonno Grill - Alex
  nonnogrill: {
    members: createMockMembers('5', 7, 80),
    owner: expectDefined(
      mockUsers.find((u) => u.id === '4'),
      'User for ID 4 (owner of event ID 5) was not found'
    )
  },

  // Amazon Bowling - Alex
  amazonbowling: {
    members: createMockMembers('6', 24, 100),
    owner: expectDefined(
      mockUsers.find((u) => u.id === '4'),
      'User for ID 4 (owner of event ID 6) was not found'
    )
  },

  // SESC 2026 - Alex
  sesc2026: {
    members: createMockMembers('7', 9, 130),
    owner: expectDefined(
      mockUsers.find((u) => u.id === '4'),
      'User for ID 4 (owner of event ID 7) was not found'
    )
  },

  // Shopping Estação - Alex
  shoppingestacao2026: {
    members: createMockMembers('8', 90, 150),
    owner: expectDefined(
      mockUsers.find((u) => u.id === '4'),
      'User for ID 4 (owner of event ID 8) was not found'
    )
  },

  // Noite de Truco - Alex
  noitejogos: {
    members: createMockMembers('9', 4, 250),
    owner: expectDefined(
      mockUsers.find((u) => u.id === '4'),
      'User for ID 4 (owner of event ID 9) was not found'
    )
  }
}
