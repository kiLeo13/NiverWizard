import { eventMemberHandlers } from './handlers/event-member'
import { eventHandlers } from './handlers/event'
import { userHandlers } from './handlers/user'

export const handlers = [...eventMemberHandlers, ...eventHandlers, ...userHandlers]
