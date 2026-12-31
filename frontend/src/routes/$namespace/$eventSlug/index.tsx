import type { JSX } from 'react/jsx-runtime'
import type { JSONContent } from '@tiptap/core'

import { RichTextEditor } from '@/components/ui/editor/RichTextEditor'
import { createFileRoute } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'
import { useQuery } from '@tanstack/react-query'
import { eventQueries, useModifyEvent } from '@/api/services/event'
import { userQueries } from '@/api/services/user'

export const Route = createFileRoute('/$namespace/$eventSlug/')({
  component: OverviewBoard
})

function OverviewBoard(): JSX.Element | null {
  const modifyEvent = useModifyEvent()
  const { namespace, eventSlug } = Route.useParams()
  const { t } = useTranslation('events')

  const { data: selfData } = useQuery(userQueries.getSelf())
  const { data: eventData } = useQuery(eventQueries.detail(namespace, eventSlug))
  const isOwner = eventData?.ownerId === selfData?.id

  const handleSave = (json: JSONContent) => {
    modifyEvent.mutate({
      namespace: namespace,
      slug: eventSlug,
      changes: { overview: json }
    })
  }

  if (!eventData) return null

  return (
    <RichTextEditor
      key={eventData.id}
      onSave={handleSave}
      content={eventData.overview}
      editable={isOwner}
      placeholder={t('editor.placeholder')}
    />
  )
}
