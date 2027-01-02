import type { JSX } from 'react/jsx-runtime'
import type { EventLocationResponse } from '@/api/schemas/event'
import type { ReactElement } from 'react'

import { TbExternalLink } from 'react-icons/tb'
import { useTranslation } from 'react-i18next'

import styles from './RedirectButton.module.css'

type RedirectButtonProps = {
  location: EventLocationResponse
  icon?: ReactElement
}

export function RedirectButton({ location, icon }: RedirectButtonProps): JSX.Element {
  const { t } = useTranslation('events')

  return (
    <a
      className={styles.button}
      href={location.mapsUrl}
      target="_blank"
      rel="noopener noreferrer"
      draggable={false}
    >
      {icon}
      {t('sidebar.actions.location.maps')}
      <TbExternalLink className={styles.link} size={16} />
    </a>
  )
}
