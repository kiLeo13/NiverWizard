import type { JSX } from 'react/jsx-runtime'
import type { SelectOption } from '@/components/ui/dropdown/DropdownOptionList'

import { IoPersonAddSharp } from 'react-icons/io5'
import { WizardAsyncDropdown } from '@/components/ui/dropdown/WizardAsyncDropdown'
import { useTranslation } from 'react-i18next'
import { userQueries } from '@/api/services/user'
import { useQueryClient } from '@tanstack/react-query'

import styles from './MemberAddButton.module.css'

export function MemberAddButton(): JSX.Element {
  const queryClient = useQueryClient()
  const { t } = useTranslation('events')

  const handleSearch = async (query: string): Promise<SelectOption[]> => {
    try {
      const data = await queryClient.fetchQuery(userQueries.search({ query }))

      return data.users.map((u) => ({
        label: u.displayName,
        value: u.id
      }))
    } catch {
      return []
    }
  }

  return (
    <WizardAsyncDropdown provider={handleSearch} onChange={() => {}} side="left">
      <button className={styles.button}>
        <IoPersonAddSharp />
        <span>{t('members.members.add')}</span>
      </button>
    </WizardAsyncDropdown>
  )
}
