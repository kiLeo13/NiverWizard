import React, { forwardRef, useMemo, useState } from 'react'

import clsx from 'clsx'
import { FiChevronDown } from 'react-icons/fi'
import { TwemojiText } from '../TwemojiText'
import { GoogleSpinner } from '../loaders/GoogleSpinner'
import {
  DropdownBase,
  type DropdownPositionProps,
  type DropdownStateProps,
  type DropdownTriggerProps
} from './DropdownBase'
import { DropdownOptionList, type SelectOption } from './DropdownOptionList'

import styles from './WizardDropdown.module.css'

export type { SelectOption }

export type WizardDropdownProps = DropdownTriggerProps &
  DropdownPositionProps &
  DropdownStateProps & {
    options: SelectOption[]
    value?: string
    onChange: (value: string, option?: SelectOption) => void

    children?: React.ReactNode
    placeholder?: string
    hasSearch?: boolean
    searchPlaceholder?: string
    invalid?: boolean
    isLoading?: boolean

    customTrigger?: React.ReactNode
    contentClassName?: string
    emptyMessage?: string
    showCompartmentLabels?: boolean
    renderOption?: (option: SelectOption, isSelected: boolean) => React.ReactNode
  }

export const WizardDropdown = forwardRef<HTMLButtonElement, WizardDropdownProps>(
  (
    {
      options,
      value,
      onChange,
      children,
      placeholder,
      hasSearch = false,
      searchPlaceholder,
      className,
      disabled = false,
      invalid = false,
      isLoading = false,
      customTrigger,
      open,
      onOpenChange,
      align = 'start',
      side,
      sideOffset = 5,
      contentClassName,
      emptyMessage,
      showCompartmentLabels = false,
      renderOption,
      ...triggerProps
    },
    ref
  ) => {
    const [searchTerm, setSearchTerm] = useState('')

    const filteredOptions = useMemo(() => {
      if (!hasSearch || !searchTerm.trim()) return options

      const normalizedSearch = searchTerm.toLowerCase().trim()
      return options.filter((option: SelectOption) =>
        option.label.toLowerCase().includes(normalizedSearch)
      )
    }, [options, searchTerm, hasSearch])

    const selectedOption = useMemo(
      () => options.find((option: SelectOption) => option.value === value),
      [options, value]
    )

    const handleOpenChange = (newOpen: boolean) => {
      if (!newOpen) {
        setSearchTerm('')
      }
      onOpenChange?.(newOpen)
    }

    const handleSelect = (selectedValue: string, option: SelectOption) => {
      onChange(selectedValue, option)
      setSearchTerm('')
    }

    const triggerElement = children ?? customTrigger ?? (
      <button
        ref={ref}
        className={clsx(styles.trigger, invalid && styles.invalid, className)}
        type="button"
        disabled={disabled || isLoading}
        {...triggerProps}
      >
        <div className={styles.valueWrapper}>
          {isLoading ? (
            <span className={styles.spinnerWrapper}>
              <GoogleSpinner size={16} />
            </span>
          ) : selectedOption ? (
            <>
              {selectedOption.icon && (
                <span className={styles.itemIcon}>{selectedOption.icon}</span>
              )}
              <span className={styles.label}>
                <TwemojiText text={selectedOption.label} />
              </span>
            </>
          ) : (
            <span className={styles.placeholder}>{placeholder || ''}</span>
          )}
        </div>

        <FiChevronDown className={styles.chevron} />
      </button>
    )

    return (
      <DropdownBase
        trigger={triggerElement}
        open={open}
        onOpenChange={handleOpenChange}
        align={align}
        side={side}
        sideOffset={sideOffset}
        contentClassName={contentClassName}
        disabled={disabled || isLoading}
        hasSearch={hasSearch}
        searchTerm={searchTerm}
        onSearchChange={setSearchTerm}
        searchPlaceholder={searchPlaceholder}
      >
        <DropdownOptionList
          options={filteredOptions}
          value={value}
          onSelect={handleSelect}
          renderOption={renderOption}
          emptyMessage={emptyMessage}
          showCompartmentLabels={showCompartmentLabels}
        />
      </DropdownBase>
    )
  }
)

WizardDropdown.displayName = 'WizardDropdown'
