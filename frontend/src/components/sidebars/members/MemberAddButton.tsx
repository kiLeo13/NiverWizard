import type { JSX } from 'react/jsx-runtime'

import { IoPersonAddSharp } from 'react-icons/io5'
import { useTranslation } from 'react-i18next'

import styles from './MemberAddButton.module.css'

export function MemberAddButton(): JSX.Element {
  const { t } = useTranslation('events')

  return (
    <button className={styles.button}>
      <IoPersonAddSharp />
      <span>{t('members.members.add')}</span>
    </button>
  )
}
