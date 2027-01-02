import type { JSX } from 'react/jsx-runtime'
import type { EventLocationResponse } from '@/api/schemas/event'

import { GoogleMapsIcon } from '@/components/icons/GoogleMapsIcon'
import { TbExternalLink } from 'react-icons/tb'
import { useTranslation } from 'react-i18next'

import styles from './VisitMapsButton.module.css'

type VisitMapsButtonProps = {
  location: EventLocationResponse
}

export function VisitMapsButton({ location }: VisitMapsButtonProps): JSX.Element {
  const { t } = useTranslation('events')

  return (
    <a
      className={styles.button}
      href={location.mapsUrl}
      target="_blank"
      rel="noopener noreferrer"
      draggable={false}
    >
      <GoogleMapsIcon size={17} />
      {t('sidebar.actions.location.maps')}
      <TbExternalLink className={styles.link} size={16} />
    </a>
  )
}
