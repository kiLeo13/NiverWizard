import type { JSX } from 'react/jsx-runtime'
import type { EventLocationResponse } from '@/api/schemas/event'
import type { Address } from '@/api/schemas/location'

import { GoogleMapsIcon } from '@/components/icons/GoogleMapsIcon'
import { TwemojiText } from '@/components/ui/TwemojiText'
import { RedirectButton } from '../../buttons/RedirectButton'
import { useTranslation } from 'react-i18next'

import styles from './LocationPage.module.css'

type LocationPageProps = {
  location: EventLocationResponse
}

export function LocationPage({ location }: LocationPageProps): JSX.Element {
  const { t } = useTranslation('events')

  return (
    <div className={styles.wrapper}>
      <header className={styles.header}>
        <h2 className={styles.title}>
          <TwemojiText text={location.name} />
        </h2>
        <div className={styles.subtitle}>
          <RedirectButton
            href={location.mapsUrl}
            label={t('sidebar.actions.location.maps')}
            icon={<GoogleMapsIcon size={17} />}
          />
          <span>{fmtAddress(location.address)}</span>
        </div>
      </header>
      <div className={styles.embedWrapper}>
        <iframe
          src={location.embedUrl}
          title={t('sidebar.actions.location.embedTitle')}
          loading="lazy"
          referrerPolicy="no-referrer-when-downgrade"
          allowFullScreen
          className={styles.embed}
        />
      </div>
    </div>
  )
}

function fmtAddress(addr: Address): string {
  const fields = [
    addr.street,
    addr.number,
    addr.neighborhood,
    `${addr.city} - ${addr.state}`,
    formatZipCode(addr.zipCode)
  ]

  return fields.filter((s) => !!s.trim()).join(', ')
}

function formatZipCode(zipCode: string): string {
  return zipCode.length === 8 ? `${zipCode.slice(0, 5)}-${zipCode.slice(5)}` : zipCode
}
