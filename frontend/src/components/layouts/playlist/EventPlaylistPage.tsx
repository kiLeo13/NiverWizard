import type { JSX } from 'react/jsx-runtime'

import { SpotifyIcon } from '@/components/icons/SpotifyIcon'
import { RedirectButton } from '@/components/buttons/RedirectButton'
import { useTranslation } from 'react-i18next'

import styles from './EventPlaylistPage.module.css'

type EventPlaylistPageProps = {
  playlist: string
}

export function EventPlaylistPage({ playlist }: EventPlaylistPageProps): JSX.Element {
  const { t } = useTranslation('events')

  return (
    <div className={styles.container}>
      <header className={styles.header}>
        <h2 className={styles.title}>{t('sidebar.actions.playlist.pageTitle')}</h2>
        <RedirectButton
          href={playlist}
          label={t('sidebar.actions.playlist.redirect')}
          icon={<SpotifyIcon size={16} color="#1ed760" />}
        />
      </header>
      <div className={styles.contents}>
        <iframe
          width="100%"
          height="100%"
          allowFullScreen
          className={styles.embed}
          allow="autoplay; clipboard-write; encrypted-media; fullscreen; picture-in-picture"
          loading="lazy"
          src={toSpotifyEmbedUrl(playlist)}
        />
      </div>
    </div>
  )
}

function toSpotifyEmbedUrl(url: string): string {
  return url.replace('/playlist/', '/embed/playlist/')
}
