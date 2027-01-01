import type { JSX } from 'react/jsx-runtime'

import { LocationPage } from '@/components/layouts/location/LocationPage'
import { createFileRoute, useNavigate } from '@tanstack/react-router'
import { useQuery } from '@tanstack/react-query'
import { eventQueries } from '@/api/services/event'
import { useEffect } from 'react'

export const Route = createFileRoute('/$namespace/$eventSlug/location')({
  component: LocationView
})

function LocationView(): JSX.Element | null {
  const navigate = useNavigate()
  const { namespace, eventSlug } = Route.useParams()

  const { data: eventData } = useQuery(eventQueries.detail(namespace, eventSlug))

  useEffect(() => {
    if (eventData && !eventData.location) {
      navigate({
        replace: true,
        to: '/$namespace/$eventSlug',
        params: { namespace, eventSlug }
      })
    }
  }, [namespace, eventSlug, eventData, navigate])

  if (!eventData?.location) return null

  return <>{eventData?.location && <LocationPage location={eventData.location} />}</>
}
