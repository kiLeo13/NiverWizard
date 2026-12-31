import type { JSX } from 'react/jsx-runtime'
import type { SelectOption } from '@/components/ui/dropdown/DropdownOptionList'
import type { EventMemberView } from '@/api/schemas/event-member'
import type { UserResponse } from '@/api/schemas/user'

import { IoPersonAddSharp } from 'react-icons/io5'
import { WizardAsyncDropdown } from '@/components/ui/dropdown/WizardAsyncDropdown'
import { eventMemberService } from '@/api/services/event-member'
import { useTranslation } from 'react-i18next'
import { userQueries } from '@/api/services/user'
import { useQueryClient } from '@tanstack/react-query'
import { useParams } from '@tanstack/react-router'

import styles from './MemberAddButton.module.css'

type MemberAddButtonProps = {
  members: EventMemberView[]
}

export function MemberAddButton({ members }: MemberAddButtonProps): JSX.Element {
  const { namespace, eventSlug } = useParams({ strict: false })
  const { t } = useTranslation('events')

  const queryClient = useQueryClient()

  const handleSearch = async (query: string): Promise<SelectOption[]> => {
    try {
      const data = await queryClient.query(userQueries.search({ query }))

      return data.users
        .filter((u) => filterMembers(u, namespace!, members))
        .map((u) => ({
          label: u.displayName,
          value: u.id
        }))
    } catch {
      return []
    }
  }

  const handleSelect = (val: string) => {
    try {
      eventMemberService.addMember(namespace!, eventSlug!, val)
    } catch (err) {
      console.error(`Failed to add member ${val} to ${namespace}/${eventSlug}`, err)
    }
  }

  return (
    <WizardAsyncDropdown provider={handleSearch} onChange={handleSelect} side="left">
      <button className={styles.button}>
        <IoPersonAddSharp />
        <span>{t('members.members.add')}</span>
      </button>
    </WizardAsyncDropdown>
  )
}

function filterMembers(u: UserResponse, namespace: string, members: EventMemberView[]): boolean {
  console.log('aaaaaaa')
  return !members.some((m) => m.userId === u.id) && u.username !== namespace
}
