import type { JSX } from 'react/jsx-runtime'

import { useTranslation } from 'react-i18next'

import styles from './EventPlaylistPage.module.css'

type EventPlaylistPageProps = {
  playlist: string
}

export function EventPlaylistPage({ playlist }: EventPlaylistPageProps): JSX.Element {
  const { t } = useTranslation('events')

  return (
    <div className={styles.container}>
      <header>
        <h2 className={styles.title}>{t('sidebar.actions.playlist.pageTitle')}</h2>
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
