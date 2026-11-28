import { delay, http, HttpResponse } from 'msw'
import { mockEventMembers } from '../data/event-member'
import { respMocks } from './respUtils'

export const eventMemberHandlers = [
  http.get('*/api/namespaces/:namespace/events/:eventSlug/members', async ({ params }) => {
    const { eventSlug } = params
    await delay(250)

    const listing = mockEventMembers[eventSlug as string]
    if (!listing) {
      return respMocks.jsonError(404, {
        errors: {
          code: 'NOT_FOUND',
          message: 'Resource not found'
        }
      })
    }

    return HttpResponse.json(listing, { status: 200 })
  })
]
