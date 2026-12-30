import type { JSX, ReactNode } from 'react'

import { NamespaceHeader } from './NamespaceHeader'
import { useQuery } from '@tanstack/react-query'
import { userQueries } from '@/api/services/user'

import styles from './BaseNamespaceMount.module.css'

interface BaseNamespaceMountProps {
  namespace: string
  children: ReactNode
}

export function BaseNamespaceMount({ namespace, children }: BaseNamespaceMountProps): JSX.Element {
  const { data: ownerData, isLoading } = useQuery(userQueries.getByUsername(namespace))

  return (
    <div className={styles.mount}>
      <NamespaceHeader ownerData={ownerData} isOwnerLoading={isLoading} />
      {children}
    </div>
  )
}
