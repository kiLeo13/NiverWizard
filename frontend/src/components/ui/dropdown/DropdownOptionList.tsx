import React, { useMemo } from 'react'

import { FiCheck } from 'react-icons/fi'
import { useTranslation } from 'react-i18next'
import { TwemojiText } from '../TwemojiText'
import { GoogleSpinner } from '../loaders/GoogleSpinner'
import { DropdownItem, DropdownLabel, DropdownSeparator } from './DropdownBase'

import styles from './DropdownOptionList.module.css'

export type SelectOption = {
  value: string
  label: string
  icon?: React.ReactNode
  compartment?: string
  disabled?: boolean
}

export type DropdownOptionListProps = {
  options: SelectOption[]
  value?: string
  onSelect: (value: string, option: SelectOption) => void
  renderOption?: (option: SelectOption, isSelected: boolean) => React.ReactNode
  emptyMessage?: string
  isLoading?: boolean
  loadingMessage?: string
  error?: Error | null
  errorMessage?: string
  showCompartmentLabels?: boolean
}

type CompartmentGroup = {
  name?: string
  options: SelectOption[]
}

export function DropdownOptionList({
  options,
  value,
  onSelect,
  renderOption,
  emptyMessage,
  isLoading = false,
  loadingMessage,
  error,
  errorMessage,
  showCompartmentLabels = false
}: DropdownOptionListProps) {
  const { t } = useTranslation('common')

  const groups = useMemo<CompartmentGroup[]>(() => {
    if (options.length === 0) return []

    const result: CompartmentGroup[] = []
    const groupMap = new Map<string, CompartmentGroup>()

    for (const option of options) {
      const compKey = option.compartment ?? ''
      let group = groupMap.get(compKey)
      if (!group) {
        group = { name: option.compartment, options: [] }
        groupMap.set(compKey, group)
        result.push(group)
      }
      group.options.push(option)
    }

    return result
  }, [options])

  if (error) {
    return <div className={styles.errorState}>{errorMessage || t('menus.select.error')}</div>
  }

  if (isLoading && options.length === 0) {
    return (
      <div className={styles.loadingState}>
        <GoogleSpinner size={18} />
        <span>{loadingMessage || t('menus.select.loading')}</span>
      </div>
    )
  }

  if (options.length === 0) {
    return <div className={styles.noResults}>{emptyMessage || t('menus.select.noResults')}</div>
  }

  // If all items are in the same compartment or have no compartment defined,
  // groups.length will be 1, so no separators will be rendered.
  const hasMultipleCompartments = groups.length > 1

  return (
    <>
      {groups.map((group, groupIndex) => (
        <React.Fragment key={group.name ?? `group-${groupIndex}`}>
          {hasMultipleCompartments && groupIndex > 0 && <DropdownSeparator />}

          {showCompartmentLabels && group.name && <DropdownLabel>{group.name}</DropdownLabel>}

          {group.options.map((option) => {
            const isSelected = value === option.value

            return (
              <DropdownItem
                key={option.value}
                disabled={option.disabled}
                onSelect={() => onSelect(option.value, option)}
              >
                {renderOption ? (
                  renderOption(option, isSelected)
                ) : (
                  <>
                    <div className={styles.itemLeft}>
                      {option.icon && <span className={styles.itemIcon}>{option.icon}</span>}
                      <span className={styles.label}>
                        <TwemojiText text={option.label} />
                      </span>
                    </div>

                    {isSelected && <FiCheck className={styles.checkIcon} />}
                  </>
                )}
              </DropdownItem>
            )
          })}
        </React.Fragment>
      ))}
    </>
  )
}
