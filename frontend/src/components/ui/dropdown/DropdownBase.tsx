import React, { forwardRef, useEffect, useRef, useState } from 'react'

import * as DropdownMenu from '@radix-ui/react-dropdown-menu'
import clsx from 'clsx'
import { FiSearch } from 'react-icons/fi'
import { useTranslation } from 'react-i18next'
import { GoogleSpinner } from '../loaders/GoogleSpinner'
import {
  DropdownBaseContext,
  useDropdownBaseContext,
  type DropdownBaseContextValue
} from './DropdownContext'

import styles from './DropdownBase.module.css'

export type DropdownTriggerProps = Omit<
  React.ComponentPropsWithoutRef<'button'>,
  'children' | 'onChange' | 'value' | 'defaultValue'
>

export type DropdownPositionProps = Pick<
  React.ComponentPropsWithoutRef<typeof DropdownMenu.Content>,
  'align' | 'side' | 'sideOffset'
>

export type DropdownStateProps = Pick<
  React.ComponentPropsWithoutRef<typeof DropdownMenu.Root>,
  'open' | 'onOpenChange'
>

export type { DropdownBaseContextValue }

export type DropdownBaseProps = DropdownPositionProps &
  DropdownStateProps & {
    trigger: React.ReactNode
    children?: React.ReactNode
    disabled?: boolean
    contentClassName?: string

    // Search props
    hasSearch?: boolean
    searchTerm?: string
    onSearchChange?: (term: string) => void
    searchPlaceholder?: string
    isSearching?: boolean

    // Layout slots
    header?: React.ReactNode
    footer?: React.ReactNode
  }

export const DropdownBase = forwardRef<HTMLDivElement, DropdownBaseProps>(
  (
    {
      trigger,
      children,
      disabled = false,
      open,
      onOpenChange,
      align = 'start',
      side,
      sideOffset = 5,
      contentClassName,
      hasSearch = false,
      searchTerm,
      onSearchChange,
      searchPlaceholder,
      isSearching = false,
      header,
      footer
    },
    ref
  ) => {
    const { t } = useTranslation('common')

    const [internalOpen, setInternalOpen] = useState(false)
    const [internalSearchTerm, setInternalSearchTerm] = useState('')

    const searchInputRef = useRef<HTMLInputElement>(null)
    const isOpen = open !== undefined ? open : internalOpen
    const currentSearch = searchTerm !== undefined ? searchTerm : internalSearchTerm

    const handleOpenChange = (newOpen: boolean) => {
      if (open === undefined) {
        setInternalOpen(newOpen)
      }

      if (!newOpen && searchTerm === undefined) {
        setInternalSearchTerm('')
      }

      onOpenChange?.(newOpen)
    }

    const handleSearchChange = (value: string) => {
      if (searchTerm === undefined) {
        setInternalSearchTerm(value)
      }
      onSearchChange?.(value)
    }

    useEffect(() => {
      if (!isOpen || !hasSearch) return

      const timeoutId = window.setTimeout(() => {
        searchInputRef.current?.focus()
      }, 0)

      return () => window.clearTimeout(timeoutId)
    }, [hasSearch, isOpen])

    const shouldKeepSearchFocus = () =>
      hasSearch && document.activeElement === searchInputRef.current

    const contextValue: DropdownBaseContextValue = {
      isOpen,
      close: () => handleOpenChange(false),
      shouldKeepSearchFocus
    }

    return (
      <DropdownBaseContext.Provider value={contextValue}>
        <DropdownMenu.Root open={isOpen} onOpenChange={handleOpenChange}>
          <DropdownMenu.Trigger asChild disabled={disabled}>
            {trigger}
          </DropdownMenu.Trigger>

          <DropdownMenu.Portal>
            <DropdownMenu.Content
              ref={ref}
              className={clsx(styles.content, contentClassName)}
              side={side}
              sideOffset={sideOffset}
              align={align}
              onCloseAutoFocus={(event) => event.preventDefault()}
            >
              {header}

              {hasSearch && (
                <div className={styles.searchWrapper}>
                  {isSearching ? (
                    <span className={styles.searchSpinner}>
                      <GoogleSpinner size={14} />
                    </span>
                  ) : (
                    <FiSearch className={styles.searchIcon} />
                  )}

                  <input
                    ref={searchInputRef}
                    type="text"
                    className={styles.searchInput}
                    placeholder={searchPlaceholder || t('menus.select.searchPlaceholder')}
                    value={currentSearch}
                    onChange={(event) => handleSearchChange(event.target.value)}
                    onKeyDown={(event) => event.stopPropagation()}
                  />
                </div>
              )}

              <div className={styles.viewport}>{children}</div>

              {footer}
            </DropdownMenu.Content>
          </DropdownMenu.Portal>
        </DropdownMenu.Root>
      </DropdownBaseContext.Provider>
    )
  }
)

DropdownBase.displayName = 'DropdownBase'

export type DropdownItemProps = React.ComponentPropsWithoutRef<typeof DropdownMenu.Item> & {
  className?: string
  children: React.ReactNode
}

export function DropdownItem({ className, children, onPointerMove, ...props }: DropdownItemProps) {
  const { shouldKeepSearchFocus } = useDropdownBaseContext()

  return (
    <DropdownMenu.Item
      className={clsx(styles.item, className)}
      onPointerMove={(event) => {
        if (shouldKeepSearchFocus()) {
          event.preventDefault()
        }
        onPointerMove?.(event)
      }}
      {...props}
    >
      {children}
    </DropdownMenu.Item>
  )
}

export function DropdownSeparator({
  className,
  ...props
}: React.ComponentPropsWithoutRef<typeof DropdownMenu.Separator>) {
  return <DropdownMenu.Separator className={clsx(styles.separator, className)} {...props} />
}

export function DropdownLabel({
  className,
  children,
  ...props
}: React.ComponentPropsWithoutRef<typeof DropdownMenu.Label>) {
  return (
    <DropdownMenu.Label className={clsx(styles.compartmentLabel, className)} {...props}>
      {children}
    </DropdownMenu.Label>
  )
}
