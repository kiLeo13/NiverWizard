import type { JSX } from 'react/jsx-runtime'
import type { GalleryStatus } from '@/api/schemas/event'

import clsx from 'clsx'

import { FiBox } from 'react-icons/fi'
import { MdOutlinePhotoLibrary } from 'react-icons/md'
import { SidebarEventSelector } from './SidebarEventSelector'
import { SidebarEventDetails } from './SidebarEventDetails'
import { SidebarActionItem } from './SidebarActionItem'
import { FaLocationDot } from 'react-icons/fa6'
import { FaSpotify } from 'react-icons/fa'
import { useTranslation } from 'react-i18next'
import { useParams } from '@tanstack/react-router'
import { useQuery } from '@tanstack/react-query'
import { eventQueries } from '@/api/services/event'

import styles from './Sidebar.module.css'

type SidebarProps = {
  namespace: string
}

export function Sidebar({ namespace }: SidebarProps): JSX.Element {
  const { eventSlug } = useParams({ strict: false })
  const { t } = useTranslation('events')

  const { data: eventData } = useQuery({
    ...eventQueries.detail(namespace, eventSlug!),
    enabled: !!eventSlug
  })

  return (
    <aside className={styles.container}>
      <div className={styles.selection}>
        <header className={styles.header}>
          <h2 className={styles.title}>{t('sidebar.selection.title')}</h2>
        </header>
        <SidebarEventSelector namespace={namespace} eventData={eventData} />
      </div>

      <div className={styles.details}>
        <header className={styles.header}>
          <h2 className={styles.title}>{t('sidebar.details.title')}</h2>
        </header>
        <SidebarEventDetails event={eventData} />
      </div>

      <div className={styles.actions}>
        <header className={clsx(styles.header, styles.actionsHeader)}>
          <h2 className={styles.title}>{t('sidebar.actions.title')}</h2>
        </header>
        <div className={styles.interactions}>
          <SidebarActionItem
            to="/$namespace/$eventSlug"
            params={{ namespace, eventSlug: eventSlug! }}
            icon={<FiBox />}
            label={t('sidebar.actions.overview')}
            activeProps={{ className: styles.active }}
            activeOptions={{ exact: true }}
            disabled={!eventData}
            draggable={false}
          />

          <SidebarActionItem
            to="/$namespace/$eventSlug/location"
            params={{ namespace, eventSlug: eventSlug! }}
            icon={<FaLocationDot />}
            label={t('sidebar.actions.location.title')}
            activeProps={{ className: styles.active }}
            disabled={!eventData || !eventData.location}
            disabledText={t('sidebar.actions.location.disabled')}
            draggable={false}
          />

          <SidebarActionItem
            to="/$namespace/$eventSlug/gallery"
            params={{ namespace, eventSlug: eventSlug! }}
            icon={<MdOutlinePhotoLibrary />}
            label={t('sidebar.actions.gallery')}
            activeProps={{ className: styles.active }}
            disabled={!eventData}
            draggable={false}
          >
            <GalleryStats gallery={eventData?.galleryStatus} />
          </SidebarActionItem>

          <SidebarActionItem
            to="/$namespace/$eventSlug/playlist"
            params={{ namespace, eventSlug: eventSlug! }}
            icon={<FaSpotify />}
            label={t('sidebar.actions.playlist.title')}
            activeProps={{ className: styles.active }}
            disabled={!eventData || !eventData.playlistUrl}
            disabledText={t('sidebar.actions.playlist.disabled')}
            draggable={false}
          />
        </div>
      </div>
    </aside>
  )
}

type GalleryStatsProps = {
  gallery: GalleryStatus | undefined
}

function GalleryStats({ gallery }: GalleryStatsProps): JSX.Element | null {
  if (!gallery) return null

  return <span className={styles.galleryCount}>{gallery.count}</span>
}
