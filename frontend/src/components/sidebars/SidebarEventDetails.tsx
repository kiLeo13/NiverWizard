import type { JSX } from 'react/jsx-runtime'
import type { ReactElement, ReactNode } from 'react'
import type { EventResponse } from '@/api/schemas/event'
import type { TFunction } from 'i18next'

import clsx from 'clsx'

import { WizardTooltip } from '../ui/WizardTooltip'
import { FaCrown } from 'react-icons/fa'
import { useQuery } from '@tanstack/react-query'
import { userQueries } from '@/api/services/user'
import { useTranslation } from 'react-i18next'
import {
  fmtDatetime,
  fmtTime,
  isDatePast,
  isDateToday,
  isDateTomorrow,
  isDateYesterday
} from '@/utils/datetimeUtils'

import styles from './SidebarEventDetails.module.css'

type SidebarEventDetailsProps = {
  event: EventResponse | undefined
}

type i18nFunc = TFunction<readonly ['common', 'events']>

export function SidebarEventDetails({ event }: SidebarEventDetailsProps): JSX.Element {
  const { t } = useTranslation(['common', 'events'])
  const { data: selfData } = useQuery(userQueries.getSelf())

  const { data: ownerData } = useQuery({
    ...userQueries.getById(event?.ownerId ?? ''),
    enabled: !!event && selfData?.id !== event.ownerId
  })

  const isSelfOwner = event?.userRole === 'owner'
  const ownerName = isSelfOwner ? t('common:you') : ownerData?.displayName
  const isPast = isDatePast(event?.startsAt)
  const startTime = fmtStarTime(t, event?.startsAt)
  const startDateTime = fmtDatetime(event?.startsAt)
  const fmtStatus = isPast
    ? t('events:sidebar.details.status.gone')
    : t('events:sidebar.details.status.scheduled')

  return (
    <div className={styles.contents}>
      <DetailItem
        label={t('events:roles.author')}
        value={fmtOwnerName(t, isSelfOwner, ownerName)}
      />

      <DetailItem
        label={t('events:sidebar.details.date')}
        value={startTime.value}
        tooltip={startTime.isShort ? startDateTime : undefined}
      />

      <DetailItem label={t('events:sidebar.details.status.title')} value={event && fmtStatus} />
    </div>
  )
}

type DetailItemProps = {
  label: string
  value: ReactNode
  tooltip?: string
}

function DetailItem({ label, value, tooltip }: DetailItemProps): JSX.Element {
  return (
    <div className={styles.detailItem}>
      <div className={clsx(styles.detailLabel, !value && styles.noLabel)}>{label}</div>
      <div className={clsx(styles.detailValue, !value && styles.noValue)}>
        <WizardTooltip disabled={!tooltip} label={tooltip}>
          {/* WizardTooltip requires us to wrap it on a ReactElement */}
          <div>{value}</div>
        </WizardTooltip>
      </div>
    </div>
  )
}

type StartTimeRow = {
  value: string | null
  isShort: boolean
}

function fmtStarTime(t: i18nFunc, startsAt: string | undefined): StartTimeRow {
  if (!startsAt)
    return {
      value: null,
      isShort: false
    }

  const isToday = isDateToday(startsAt)
  const isTomorrow = isDateTomorrow(startsAt)
  const isYesterday = isDateYesterday(startsAt)
  const startTime = fmtTime(startsAt)

  if (isToday)
    return {
      value: `${t('common:date.today')}, ${startTime}`,
      isShort: true
    }

  if (isTomorrow)
    return {
      value: `${t('common:date.tomorrow')}, ${startTime}`,
      isShort: true
    }

  if (isYesterday)
    return {
      value: `${t('common:date.yesterday')}, ${startTime}`,
      isShort: true
    }

  return {
    value: fmtDatetime(startTime),
    isShort: false
  }
}

function fmtOwnerName(t: i18nFunc, isSelfOwner: boolean, name: string | undefined): ReactElement {
  if (!isSelfOwner) {
    return <span>{name}</span>
  }

  return (
    <>
      <span>{name}</span>
      <WizardTooltip label={t('events:sidebar.ownerCrown')}>
        <FaCrown color="#ece361" />
      </WizardTooltip>
    </>
  )
}
