import { createContext, useContext } from 'react'

export type DropdownBaseContextValue = {
  isOpen: boolean
  close: () => void
  shouldKeepSearchFocus: () => boolean
}

export const DropdownBaseContext = createContext<DropdownBaseContextValue | null>(null)

export function useDropdownBaseContext(): DropdownBaseContextValue {
  const context = useContext(DropdownBaseContext)
  if (!context) {
    throw new Error('useDropdownBaseContext must be used within a DropdownBase')
  }
  return context
}
