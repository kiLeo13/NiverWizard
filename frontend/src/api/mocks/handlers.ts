import { eventMemberHandlers } from './handlers/event-member'
import { eventHandlers } from './handlers/event'
import { namespaceHandlers } from './handlers/namespace'
import { userHandlers } from './handlers/user'

export const handlers = [...eventMemberHandlers, ...eventHandlers, ...namespaceHandlers, ...userHandlers]
