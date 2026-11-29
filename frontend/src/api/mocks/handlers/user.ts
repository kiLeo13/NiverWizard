import type { ListUsersResponse } from '@/api/schemas/user'

import { delay, http, HttpResponse } from 'msw'
import { mockUsers } from '../data/users'
import { respMocks } from './respUtils'

export const userHandlers = [
  http.get('*/api/users/:userId', async ({ params }) => {
    const { userId } = params
    await delay(250)
    
    // Yes, we are maria ^^
    const lookupId = userId === 'me' ? '2' : userId
    const user = mockUsers.find((u) => u.id === lookupId)
    if (!user) {
      return respMocks.jsonError(404, {
        errors: {
          code: 'NOT_FOUND',
          message: 'Resource not found'
        }
      })
    }
    
    return HttpResponse.json(user, { status: 200 })
  }),
  
  http.get('*/api/users/search', async ({ request }) => {
    const url = new URL(request.url)
    await delay(250)

    const query = url.searchParams.get('query') || ''
    const limit = numberParam(url.searchParams.get('limit'), 0)

    let users = mockUsers.filter((u) => u.displayName.toLowerCase().includes(query.toLowerCase()))
    if (limit > 0) {
      users = users.slice(0, limit)
    }

    const resp: ListUsersResponse = {
      users: users,
      hasMore: true
    }
    return HttpResponse.json(resp, { status: 200 })
  })
]

function numberParam(str: string | null, fallback = 0): number {
  if (!str) return fallback

  const parsed = Number(str)
  return Number.isSafeInteger(parsed) ? parsed : fallback
}
