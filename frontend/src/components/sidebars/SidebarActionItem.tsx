import type { JSX } from 'react/jsx-runtime'
import type { ReactNode } from 'react'
import { createLink, type CreateLinkProps } from '@tanstack/react-router'

import clsx from 'clsx'

import { FaLock } from 'react-icons/fa6'

import styles from './SidebarActionItem.module.css'

type SidebarActionItemProps = CreateLinkProps & {
  icon: ReactNode
  label: string
  disabled?: boolean
  className?: string
  draggable?: boolean
}

function SidebarActionItemBase({
  icon,
  label,
  disabled,
  className,
  draggable,
  ...linkProps
}: SidebarActionItemProps): JSX.Element {
  return (
    <a
      {...(linkProps as React.ComponentPropsWithRef<'a'>)}
      draggable={draggable}
      className={clsx(styles.item, disabled && styles.disabled, className)}
    >
      {disabled ? <FaLock size={14} /> : icon}
      <span className={styles.label}>{label}</span>
    </a>
  )
}

const SidebarActionLink = createLink(SidebarActionItemBase)

export { SidebarActionLink as SidebarActionItem }
