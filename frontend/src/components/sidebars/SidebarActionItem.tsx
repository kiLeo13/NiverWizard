import type { JSX } from 'react/jsx-runtime'
import type { ReactNode } from 'react'

import clsx from 'clsx'

import { FaLock } from 'react-icons/fa6'
import { WizardTooltip } from '../ui/WizardTooltip'
import { createLink, type CreateLinkProps } from '@tanstack/react-router'

import styles from './SidebarActionItem.module.css'

type SidebarActionItemProps = CreateLinkProps & {
  icon: ReactNode
  label: string
  disabled?: boolean
  disabledText?: string
  className?: string
  draggable?: boolean
  children?: ReactNode
}

function SidebarActionItemBase({
  icon,
  label,
  disabled,
  disabledText,
  className,
  draggable,
  children,
  ...linkProps
}: SidebarActionItemProps): JSX.Element {
  const showTooltip = disabled && disabledText

  return (
    <WizardTooltip disabled={!showTooltip} label={disabledText}>
      <a
        {...(linkProps as React.ComponentPropsWithRef<'a'>)}
        draggable={draggable}
        className={clsx(styles.item, disabled && styles.disabled, className)}
      >
        <div className={styles.contents}>
          {disabled ? <FaLock size={14} /> : icon}
          <span className={styles.label}>{label}</span>
        </div>
        <div className={styles.right}>{children}</div>
      </a>
    </WizardTooltip>
  )
}

const SidebarActionLink = createLink(SidebarActionItemBase)

export { SidebarActionLink as SidebarActionItem }
