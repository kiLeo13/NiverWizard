import type { JSX } from 'react/jsx-runtime'
import type { ReactElement } from 'react'

import { TbExternalLink } from 'react-icons/tb'

import styles from './RedirectButton.module.css'

type RedirectButtonProps = {
  href: string
  label: string
  icon?: ReactElement
}

export function RedirectButton({ href, label, icon }: RedirectButtonProps): JSX.Element {
  return (
    <a
      className={styles.button}
      href={href}
      target="_blank"
      rel="noopener noreferrer"
      draggable={false}
    >
      {icon}
      {label}
      <TbExternalLink className={styles.link} size={16} />
    </a>
  )
}
