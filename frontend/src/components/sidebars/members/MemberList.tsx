import type { JSX } from 'react/jsx-runtime'

import type { ListEventMemberResponse } from '@/api/schemas/event-member'

import styles from './MemberList.module.css'

type MemberListProps = {
  namespace: string
  eventSlug: string | undefined
  members: ListEventMemberResponse | undefined
}

export function MemberList({}: MemberListProps): JSX.Element {
  return (
    <div className={styles.container}>

    </div>
  )
}
