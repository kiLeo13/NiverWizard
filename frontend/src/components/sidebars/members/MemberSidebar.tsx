import type { JSX } from 'react/jsx-runtime'

import { MemberList } from './MemberList'
import { MemberAddButton } from './MemberAddButton'
import { eventMemberQueries } from '@/api/services/event-member'
import { useTranslation } from 'react-i18next'
import { eventQueries } from '@/api/services/event'
import { useParams } from '@tanstack/react-router'
import { useQuery } from '@tanstack/react-query'

import styles from './MemberSidebar.module.css'

type MemberListProps = {
  namespace: string
}

export function MemberSidebar({ namespace }: MemberListProps): JSX.Element {
  const { eventSlug } = useParams({ strict: false })
  const { t } = useTranslation('events')

  const { data: eventData } = useQuery({
    ...eventQueries.detail(namespace, eventSlug!),
    enabled: !!eventSlug
  })

  const { data: members } = useQuery({
    ...eventMemberQueries.listByEvent(namespace, eventSlug!),
    enabled: !!eventSlug
  })
  const memberCount = members?.members.length || 0

  return (
    <aside className={styles.container}>
      <div className={styles.members}>
        <header className={styles.header}>
          <h2 className={styles.title}>{t('members.members.title', { count: memberCount })}</h2>
        </header>
        <MemberAddButton />
        <MemberList namespace={namespace} eventSlug={eventData?.slug} members={members} />
      </div>
    </aside>
  )
}
