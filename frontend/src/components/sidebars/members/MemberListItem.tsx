import type { JSX } from 'react/jsx-runtime'
import type { UserResponse } from '@/api/schemas/user'
import type { EventMemberResponse } from '@/api/schemas/event-member'

import { FaUser } from 'react-icons/fa'
import { TwemojiText } from '@/components/ui/TwemojiText'

import styles from './MemberListItem.module.css'

type MemberProps = {
  member: EventMemberResponse | undefined
  isOwner: false
}

type OwnerProps = {
  member: UserResponse | undefined
  isOwner: true
}

type MemberListItemProps = MemberProps | OwnerProps

export function MemberListItem({ member, isOwner }: MemberListItemProps): JSX.Element | null {
  if (!member) return null
  const user = isOwner ? member : member.user

  return (
    <div className={styles.row}>
      <div className={styles.avatar}>
        <FaUser size={14} />
      </div>
      <div className={styles.body}>
        <div className={styles.name}>{user.displayName}</div>
        {user.bio && (
          <div className={styles.bio}>
            <TwemojiText text={user.bio} />
          </div>
        )}
      </div>
    </div>
  )
}
