import type { JSX } from 'react/jsx-runtime'

import { MemberList } from './MemberList'
import { MemberAddButton } from './MemberAddButton'
import { eventMemberQueries } from '@/api/services/event-member'
import { useTranslation } from 'react-i18next'
import { useParams } from '@tanstack/react-router'
import { useQuery } from '@tanstack/react-query'
import { userQueries } from '@/api/services/user'

import styles from './MemberSidebar.module.css'
import { eventQueries } from '@/api/services/event'

type MemberListProps = {
  namespace: string
}

export function MemberSidebar({ namespace }: MemberListProps): JSX.Element {
  const { eventSlug } = useParams({ strict: false })
  const { t } = useTranslation('events')

  const { data: members } = useQuery({
    ...eventMemberQueries.listByEvent(namespace, eventSlug!),
    enabled: !!eventSlug
  })

  const { data: eventData } = useQuery({
    ...eventQueries.detail(namespace, eventSlug!),
    enabled: !!eventSlug
  })

  const { data: selfData } = useQuery(userQueries.getSelf())

  const memberCount = members?.members.length || 0
  const isOwner = selfData?.id === eventData?.ownerId

  return (
    <aside className={styles.container}>
      <header className={styles.header}>
        <h2 className={styles.title}>{t('members.members.title', { count: memberCount + 1 })}</h2>
      </header>
      {isOwner && <MemberAddButton members={members?.members || []} />}
      <MemberList members={members} />
    </aside>
  )
}
