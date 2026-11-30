import React, { forwardRef, useCallback, useEffect, useMemo, useRef, useState } from 'react'

import clsx from 'clsx'

import { debounce } from 'lodash-es'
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

import styles from './WizardAsyncDropdown.module.css'

export type WizardAsyncDropdownProps = DropdownTriggerProps &
  DropdownPositionProps &
  DropdownStateProps & {
    provider: (search: string, signal?: AbortSignal) => Promise<SelectOption[]>
    value?: string
    onChange: (value: string, option?: SelectOption) => void

    children?: React.ReactNode
    debounceMs?: number
    minSearchLength?: number
    initialOptions?: SelectOption[]
    selectedOption?: SelectOption

    placeholder?: string
    hasSearch?: boolean
    searchPlaceholder?: string
    invalid?: boolean
    isLoading?: boolean

    customTrigger?: React.ReactNode
    contentClassName?: string
    emptyMessage?: string
    loadingMessage?: string
    errorMessage?: string
    showCompartmentLabels?: boolean
    renderOption?: (option: SelectOption, isSelected: boolean) => React.ReactNode
  }

export const WizardAsyncDropdown = forwardRef<HTMLButtonElement, WizardAsyncDropdownProps>(
  (
    {
      provider,
      value,
      onChange,
      children,
      debounceMs = 300,
      minSearchLength = 0,
      initialOptions = [],
      selectedOption: controlledSelectedOption,
      placeholder,
      hasSearch = true,
      searchPlaceholder,
      className,
      disabled = false,
      invalid = false,
      isLoading: externalIsLoading,
      customTrigger,
      open,
      onOpenChange,
      align = 'start',
      side,
      sideOffset = 5,
      contentClassName,
      emptyMessage,
      loadingMessage,
      errorMessage,
      showCompartmentLabels = false,
      renderOption,
      ...triggerProps
    },
    ref
  ) => {
    const [searchTerm, setSearchTerm] = useState('')
    const [options, setOptions] = useState<SelectOption[]>(initialOptions)
    const [internalIsLoading, setInternalIsLoading] = useState(false)
    const [error, setError] = useState<Error | null>(null)
    const [cachedSelectedOption, setCachedSelectedOption] = useState<SelectOption | undefined>(
      controlledSelectedOption
    )

    const [internalOpen, setInternalOpen] = useState(false)
    const isOpen = open !== undefined ? open : internalOpen
    const isFetching = externalIsLoading ?? internalIsLoading

    const abortControllerRef = useRef<AbortController | null>(null)
    const requestIdRef = useRef(0)
    const hasFetchedInitialRef = useRef(false)

    // Update cached selected option if controlled prop changes or matching option is found
    useEffect(() => {
      if (controlledSelectedOption) {
        setCachedSelectedOption(controlledSelectedOption)
        return
      }

      if (value) {
        const found = options.find((opt) => opt.value === value)
        if (found) {
          setCachedSelectedOption(found)
        }
      }
    }, [controlledSelectedOption, value, options])

    const fetchResults = useCallback(
      async (query: string) => {
        abortControllerRef.current?.abort()
        const controller = new AbortController()
        abortControllerRef.current = controller

        const currentRequestId = ++requestIdRef.current
        setInternalIsLoading(true)
        setError(null)

        try {
          const results = await provider(query, controller.signal)
          if (currentRequestId === requestIdRef.current) {
            setOptions(results)
            setInternalIsLoading(false)
          }
        } catch (err: unknown) {
          if (controller.signal.aborted) return

          if (currentRequestId === requestIdRef.current) {
            setError(err instanceof Error ? err : new Error(String(err)))
            setInternalIsLoading(false)
          }
        }
      },
      [provider]
    )

    // lodash-es debounce function
    const debouncedFetch = useMemo(() => {
      return debounce((query: string) => {
        fetchResults(query)
      }, debounceMs)
    }, [fetchResults, debounceMs])

    useEffect(() => {
      return () => {
        debouncedFetch.cancel()
      }
    }, [debouncedFetch])

    // Handle search term typing
    useEffect(() => {
      if (!isOpen) return

      if (searchTerm.length < minSearchLength) {
        debouncedFetch.cancel()
        if (initialOptions.length > 0) {
          setOptions(initialOptions)
        }
        setInternalIsLoading(false)
        return
      }

      debouncedFetch(searchTerm)
    }, [searchTerm, minSearchLength, debouncedFetch, isOpen, initialOptions])

    // Initial fetch when opened if options are empty and minSearchLength is 0
    useEffect(() => {
      if (isOpen && !hasFetchedInitialRef.current && minSearchLength === 0) {
        hasFetchedInitialRef.current = true
        fetchResults(searchTerm)
      }
    }, [isOpen, minSearchLength, fetchResults, searchTerm])

    const handleOpenChange = (newOpen: boolean) => {
      if (open === undefined) {
        setInternalOpen(newOpen)
      }

      if (!newOpen) {
        setSearchTerm('')
        debouncedFetch.cancel()
        abortControllerRef.current?.abort()
        setInternalIsLoading(false)
        if (initialOptions.length > 0) {
          setOptions(initialOptions)
        }
      }

      onOpenChange?.(newOpen)
    }

    const handleSelect = (selectedValue: string, option: SelectOption) => {
      setCachedSelectedOption(option)
      onChange(selectedValue, option)
      setSearchTerm('')
    }

    const currentSelectedOption = controlledSelectedOption || cachedSelectedOption

    const triggerElement = children ?? customTrigger ?? (
      <button
        ref={ref}
        className={clsx(styles.trigger, invalid && styles.invalid, className)}
        type="button"
        disabled={disabled || externalIsLoading}
        {...triggerProps}
      >
        <div className={styles.valueWrapper}>
          {externalIsLoading ? (
            <span className={styles.spinnerWrapper}>
              <GoogleSpinner size={16} />
            </span>
          ) : currentSelectedOption ? (
            <>
              {currentSelectedOption.icon && (
                <span className={styles.itemIcon}>{currentSelectedOption.icon}</span>
              )}
              <span className={styles.label}>
                <TwemojiText text={currentSelectedOption.label} />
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
        open={isOpen}
        onOpenChange={handleOpenChange}
        align={align}
        side={side}
        sideOffset={sideOffset}
        contentClassName={contentClassName}
        disabled={disabled || externalIsLoading}
        hasSearch={hasSearch}
        searchTerm={searchTerm}
        onSearchChange={setSearchTerm}
        searchPlaceholder={searchPlaceholder}
        isSearching={isFetching}
      >
        <DropdownOptionList
          options={options}
          value={value}
          onSelect={handleSelect}
          renderOption={renderOption}
          emptyMessage={emptyMessage}
          isLoading={isFetching}
          loadingMessage={loadingMessage}
          error={error}
          errorMessage={errorMessage}
          showCompartmentLabels={showCompartmentLabels}
        />
      </DropdownBase>
    )
  }
)

WizardAsyncDropdown.displayName = 'WizardAsyncDropdown'

// Convenient alias
export const AsyncDropdown = WizardAsyncDropdown
