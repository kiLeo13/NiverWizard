import type { ListEventsResponse } from '@/api/schemas/event'

import { delay, http, HttpResponse } from 'msw'
import { mockEvents } from '../data/events'
import { respMocks } from './respUtils'
import { mockUsers } from '../data/users'

export const eventHandlers = [
  http.get('*/api/namespaces/:namespace/events', async ({ params }) => {
    const { namespace } = params
    await delay(250)

    const owner = mockUsers.find((n) => n.username === namespace)
    if (!owner) {
      return respMocks.jsonError(404, {
        errors: {
          code: 'NOT_FOUND',
          message: 'Resource not found'
        }
      })
    }

    // The real API will also check whether the requester has access to this event,
    // but chill, this is just a mock ^^
    const events = mockEvents.filter((e) => e.ownerId === owner.id)
    const resp: ListEventsResponse = {
      hasMore: false,
      events: events.map((e) => ({
        id: e.id,
        name: e.name,
        slug: e.slug,
        startsAt: e.startsAt,
        createdAt: e.createdAt
      }))
    }

    return HttpResponse.json(resp, { status: 200 })
  }),

  http.get('*/api/namespaces/:namespace/events/:eventSlug', async ({ params }) => {
    const { eventSlug } = params
    await delay(250)

    const event = mockEvents.find((e) => e.slug === eventSlug)
    if (!event) {
      return respMocks.jsonError(404, {
        errors: {
          code: 'NOT_FOUND',
          message: 'Resource not found'
        }
      })
    }

    return HttpResponse.json(event)
  })
]
