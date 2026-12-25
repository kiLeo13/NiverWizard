import type { JSX } from 'react/jsx-runtime'
import type { ListEventMembersResponse } from '@/api/schemas/event-member'

import { MemberListItem } from './MemberListItem'

import styles from './MemberList.module.css'

type MemberListProps = {
  members: ListEventMembersResponse | undefined
}

export function MemberList({ members }: MemberListProps): JSX.Element {
  return (
    <div className={styles.container}>
      <MemberListItem member={members?.owner} isOwner />

      {members?.members.map((m) => (
        <MemberListItem key={m.user.id} member={m} isOwner={false} />
      ))}
    </div>
  )
}
