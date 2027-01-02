import type { JSX } from 'react/jsx-runtime'

import { createFileRoute, useNavigate } from '@tanstack/react-router'
import { useQuery } from '@tanstack/react-query'
import { eventQueries } from '@/api/services/event'
import { useEffect } from 'react'
import { EventPlaylistPage } from '@/components/layouts/playlist/EventPlaylistPage'

export const Route = createFileRoute('/$namespace/$eventSlug/playlist')({
  component: PlaylistView
})

function PlaylistView(): JSX.Element | null {
  const navigate = useNavigate()
  const { namespace, eventSlug } = Route.useParams()

  const { data: eventData } = useQuery(eventQueries.detail(namespace, eventSlug))

  useEffect(() => {
    if (eventData && !eventData.playlistUrl) {
      navigate({
        replace: true,
        to: '/$namespace/$eventSlug',
        params: { namespace, eventSlug }
      })
    }
  }, [namespace, eventSlug, eventData, navigate])

  if (!eventData?.playlistUrl) return null

  return <EventPlaylistPage playlist={eventData.playlistUrl} />
}
