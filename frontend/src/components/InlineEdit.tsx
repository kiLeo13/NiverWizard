import type { JSX } from 'react/jsx-runtime'
import { useRef, useState, type ComponentProps, type KeyboardEvent } from 'react'

import clsx from 'clsx'

import styles from './InlineEdit.module.css'

type InlineEditProps = Omit<
  ComponentProps<'input'>,
  'value' | 'defaultValue' | 'readOnly' | 'onChange' | 'onClick' | 'onBlur' | 'onKeyDown' | 'ref'
> & {
  value: string
  onSave: (nextValue: string) => void
}

export function InlineEdit({ value, onSave, className, ...rest }: InlineEditProps): JSX.Element {
  const [isEditing, setIsEditing] = useState(false)
  const [draft, setDraft] = useState(value)
  const isEditingRef = useRef(false)
  const ref = useRef<HTMLInputElement>(null)

  const startEditing = () => {
    if (isEditingRef.current) return
    isEditingRef.current = true
    setDraft(value)
    setIsEditing(true)
  }

  const commit = () => {
    if (!isEditingRef.current) return
    isEditingRef.current = false
    setIsEditing(false)
    if (draft !== value) {
      onSave(draft)
    }
  }

  const cancel = () => {
    if (!isEditingRef.current) return
    isEditingRef.current = false
    setIsEditing(false)
  }

  const handleKeyDown = (e: KeyboardEvent<HTMLInputElement>) => {
    if (e.nativeEvent.isComposing) return

    if (!isEditingRef.current) {
      if (e.key === 'Enter') {
        e.preventDefault()
        startEditing()
      }
      return
    }

    if (e.key === 'Enter') {
      e.preventDefault()
      commit()
      ref.current?.blur()
      return
    }

    if (e.key === 'Escape') {
      e.preventDefault()
      e.stopPropagation()
      cancel()
      ref.current?.blur()
    }
  }

  return (
    <input
      ref={ref}
      className={clsx(styles.input, className)}
      {...rest}
      value={isEditing ? draft : value}
      readOnly={!isEditing}
      onClick={startEditing}
      onChange={(e) => setDraft(e.target.value)}
      onKeyDown={handleKeyDown}
      onBlur={commit}
    />
  )
}
