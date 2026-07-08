/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/
import { useState, useCallback, useMemo } from 'react'
import { useQuery, useQueryClient, useIsFetching } from '@tanstack/react-query'
import { useNavigate, getRouteApi } from '@tanstack/react-router'
import type { Table } from '@tanstack/react-table'
import { Boxes, Eye, EyeOff, type LucideIcon } from 'lucide-react'
import { useTranslation } from 'react-i18next'

import { Button } from '@/components/ui/button'
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from '@/components/ui/tooltip'
import { useIsAdmin } from '@/hooks/use-admin'
import { getLobeIcon } from '@/lib/lobe-icon'
import { cn } from '@/lib/utils'

import {
  getUsageLogChannelOptions,
  getUsageLogGroupOptions,
  type UsageLogSelectOption,
} from '../api'
import {
  LOG_TYPE_ALL_VALUE,
  LOG_TYPE_ENUM,
  OTHER_LOG_TYPE_VALUES,
  QUICK_MODEL_OTHER_VALUE,
  REQUEST_LOG_TYPE_VALUES,
} from '../constants'
import { buildSearchParams } from '../lib/filter'
import { getDefaultTimeRange } from '../lib/utils'
import type { CommonLogFilters, LogCategory } from '../types'
import { CommonLogsStats } from './common-logs-stats'
import { CompactDateTimeRangePicker } from './compact-date-time-range-picker'
import {
  LogsFilterField,
  LogsFilterInput,
  LogsFilterToolbar,
} from './logs-filter-toolbar'
import { useUsageLogsContext } from './usage-logs-provider'

const route = getRouteApi('/_authenticated/usage-logs/$section')
const logTypeValues = [
  LOG_TYPE_ALL_VALUE,
  '0',
  '1',
  '2',
  '3',
  '4',
  '5',
  '6',
  '7',
] as const
const ALL_FILTER_VALUE = '__all__'
const QUICK_MODEL_FILTERS = [
  {
    label: 'OpenAI',
    value: '%gpt%',
    icon: 'OpenAI.Color',
    LucideIcon: undefined,
  },
  {
    label: 'Anthropic',
    value: '%claude%',
    icon: 'Claude.Color',
    LucideIcon: undefined,
  },
  {
    label: 'Gemini',
    value: '%gemini%',
    icon: 'Gemini.Color',
    LucideIcon: undefined,
  },
  {
    label: 'Other',
    value: QUICK_MODEL_OTHER_VALUE,
    icon: undefined,
    LucideIcon: Boxes,
  },
] as const

type LogTypeValue = (typeof logTypeValues)[number]
type QuickModelFilterValue = (typeof QUICK_MODEL_FILTERS)[number]['value']

const REQUEST_TYPE_FILTERS = [
  { label: 'All Types', value: LOG_TYPE_ALL_VALUE },
  { label: 'Consume', value: String(LOG_TYPE_ENUM.CONSUME) },
  { label: 'Error', value: String(LOG_TYPE_ENUM.ERROR) },
] as const

const OTHER_TYPE_FILTERS = [
  { label: 'All Types', value: LOG_TYPE_ALL_VALUE },
  { label: 'Unknown', value: String(LOG_TYPE_ENUM.UNKNOWN) },
  { label: 'Top-up', value: String(LOG_TYPE_ENUM.TOPUP) },
  { label: 'Manage', value: String(LOG_TYPE_ENUM.MANAGE) },
  { label: 'System', value: String(LOG_TYPE_ENUM.SYSTEM) },
  { label: 'Refund', value: String(LOG_TYPE_ENUM.REFUND) },
] as const

function isLogTypeValue(value: string): value is LogTypeValue {
  return (logTypeValues as readonly string[]).includes(value)
}

function isQuickModelFilterValue(value: unknown): value is QuickModelFilterValue {
  return (
    typeof value === 'string' &&
    QUICK_MODEL_FILTERS.some((filter) => filter.value === value)
  )
}

interface CommonLogsFilterBarProps<TData> {
  table: Table<TData>
  logCategory: Extract<LogCategory, 'common' | 'other'>
}

function getSelectedOptionLabel(
  options: UsageLogSelectOption[],
  value: string | undefined,
  fallback: string
) {
  if (!value) return fallback
  return options.find((option) => option.value === value)?.label ?? value
}

function LogsFilterSelect(props: {
  value?: string
  fallbackLabel: string
  options: UsageLogSelectOption[]
  onChange: (value: string | undefined) => void
}) {
  let selectOptions = props.options
  if (
    props.value &&
    !props.options.some((option) => option.value === props.value)
  ) {
    selectOptions = [
      { value: props.value, label: props.value },
      ...props.options,
    ]
  }

  return (
    <Select
      value={props.value || ALL_FILTER_VALUE}
      onValueChange={(value) => {
        props.onChange(
          value === null || value === ALL_FILTER_VALUE ? undefined : value
        )
      }}
    >
      <SelectTrigger>
        <SelectValue>
          {getSelectedOptionLabel(
            selectOptions,
            props.value,
            props.fallbackLabel
          )}
        </SelectValue>
      </SelectTrigger>
      <SelectContent alignItemWithTrigger={false}>
        <SelectGroup>
          <SelectItem value={ALL_FILTER_VALUE}>
            {props.fallbackLabel}
          </SelectItem>
          {selectOptions.map((option) => (
            <SelectItem key={option.value} value={option.value}>
              {option.label}
            </SelectItem>
          ))}
        </SelectGroup>
      </SelectContent>
    </Select>
  )
}

function FilterPill(props: {
  active: boolean
  children: React.ReactNode
  onClick: () => void
}) {
  return (
    <Button
      type='button'
      variant='outline'
      size='sm'
      onClick={props.onClick}
      className={cn(
        'h-7 rounded-full border-border/80 bg-background px-2.5 text-xs font-semibold shadow-none transition-colors sm:h-8 sm:px-3 sm:text-sm',
        'hover:border-primary/50 hover:bg-primary/5 hover:text-primary',
        props.active &&
          'border-primary/40 bg-primary/10 text-primary shadow-sm hover:bg-primary/15 hover:text-primary'
      )}
    >
      {props.children}
    </Button>
  )
}

function ProviderFilterIcon(props: {
  icon?: string
  LucideIcon?: LucideIcon
  label: string
}) {
  const Icon = props.LucideIcon

  return (
    <span
      className='inline-flex size-3.5 shrink-0 items-center justify-center'
      title={props.label}
      aria-label={props.label}
    >
      {Icon ? <Icon className='size-3.5' aria-hidden='true' /> : null}
      {!Icon ? getLobeIcon(props.icon, 14) : null}
    </span>
  )
}

export function CommonLogsFilterBar<TData>(
  props: CommonLogsFilterBarProps<TData>
) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const searchParams = route.useSearch()
  const isAdmin = useIsAdmin()
  const { sensitiveVisible, setSensitiveVisible } = useUsageLogsContext()
  const fetchingLogs = useIsFetching({ queryKey: ['logs'] })
  const isConsumeLogs = props.logCategory === 'common'
  const isOtherLogs = props.logCategory === 'other'

  const routeState = useMemo(() => {
    const { start, end } = getDefaultTimeRange()
    const nextFilters: CommonLogFilters = {
      startTime: searchParams.startTime
        ? new Date(searchParams.startTime)
        : start,
      endTime: searchParams.endTime ? new Date(searchParams.endTime) : end,
      channel: searchParams.channel || undefined,
      model: isQuickModelFilterValue(searchParams.model)
        ? searchParams.model
        : undefined,
      token: searchParams.token || undefined,
      group: searchParams.group || undefined,
      userId: searchParams.userId || undefined,
      username: searchParams.username || undefined,
      requestId: searchParams.requestId || undefined,
    }

    const typeArr = searchParams.type
    const parsedLogType =
      Array.isArray(typeArr) &&
      typeArr.length === 1 &&
      isLogTypeValue(typeArr[0])
        ? typeArr[0]
        : LOG_TYPE_ALL_VALUE
    let nextLogType = parsedLogType
    const parsedLogTypeNumber = Number(parsedLogType)
    const isValidOtherType =
      parsedLogType === LOG_TYPE_ALL_VALUE ||
      (Number.isFinite(parsedLogTypeNumber) &&
        (OTHER_LOG_TYPE_VALUES as readonly number[]).includes(
          parsedLogTypeNumber
        ))
    if (props.logCategory === 'other' && !isValidOtherType) {
      nextLogType = LOG_TYPE_ALL_VALUE
    }
    const isValidRequestType =
      parsedLogType === LOG_TYPE_ALL_VALUE ||
      (Number.isFinite(parsedLogTypeNumber) &&
        (REQUEST_LOG_TYPE_VALUES as readonly number[]).includes(
          parsedLogTypeNumber
        ))
    if (props.logCategory === 'common' && !isValidRequestType) {
      nextLogType = LOG_TYPE_ALL_VALUE
    }

    return {
      key: [
        nextFilters.startTime?.getTime(),
        nextFilters.endTime?.getTime(),
        nextFilters.channel,
        nextFilters.model,
        nextFilters.token,
        nextFilters.group,
        nextFilters.userId,
        nextFilters.username,
        nextFilters.requestId,
        nextLogType,
        props.logCategory,
      ].join('|'),
      filters: nextFilters,
      logType: nextLogType,
    }
  }, [
    searchParams.startTime,
    searchParams.endTime,
    searchParams.channel,
    searchParams.model,
    searchParams.token,
    searchParams.group,
    searchParams.userId,
    searchParams.username,
    searchParams.requestId,
    searchParams.type,
    props.logCategory,
  ])
  const [draftState, setDraftState] = useState(routeState)

  if (draftState.key !== routeState.key) {
    setDraftState(routeState)
  }

  const filters = draftState.filters
  const logType = draftState.logType
  const { data: channelOptions = [] } = useQuery({
    queryKey: ['usage-log-filter-options', 'channels'],
    queryFn: getUsageLogChannelOptions,
    enabled: isAdmin,
    staleTime: 5 * 60 * 1000,
  })
  const { data: groupOptions = [] } = useQuery({
    queryKey: ['usage-log-filter-options', 'groups', isAdmin],
    queryFn: () => getUsageLogGroupOptions(isAdmin),
    staleTime: 5 * 60 * 1000,
  })
  const handleChange = useCallback(
    (field: keyof CommonLogFilters, value: Date | string | undefined) => {
      setDraftState((prev) => ({
        ...prev,
        filters: { ...prev.filters, [field]: value },
      }))
    },
    []
  )

  const applyFilters = useCallback(
    (nextFilters: CommonLogFilters, nextLogType: LogTypeValue) => {
      const filterParams = buildSearchParams(nextFilters, props.logCategory)
      const shouldPersistTypeFilter =
        isOtherLogs ||
        (props.logCategory === 'common' && nextLogType !== LOG_TYPE_ALL_VALUE)
      navigate({
        to: '/usage-logs/$section',
        params: { section: props.logCategory },
        search: {
          ...filterParams,
          ...(shouldPersistTypeFilter ? { type: [nextLogType] } : {}),
          page: 1,
        },
      })
      queryClient.invalidateQueries({ queryKey: ['logs'] })
      queryClient.invalidateQueries({ queryKey: ['usage-logs-stats'] })
    },
    [isOtherLogs, navigate, props.logCategory, queryClient]
  )

  const handleApply = useCallback(() => {
    applyFilters(filters, logType)
  }, [applyFilters, filters, logType])

  const handleReset = useCallback(() => {
    const { start, end } = getDefaultTimeRange()
    const resetFilters: CommonLogFilters = { startTime: start, endTime: end }
    setDraftState({
      key: '',
      filters: resetFilters,
      logType: LOG_TYPE_ALL_VALUE,
    })

    navigate({
      to: '/usage-logs/$section',
      params: { section: props.logCategory },
      search: {
        page: 1,
        ...(isOtherLogs ? { type: [LOG_TYPE_ALL_VALUE] } : {}),
        startTime: start.getTime(),
        endTime: end.getTime(),
      },
    })
    queryClient.invalidateQueries({ queryKey: ['logs'] })
    queryClient.invalidateQueries({ queryKey: ['usage-logs-stats'] })
  }, [isOtherLogs, navigate, props.logCategory, queryClient])

  const handleKeyDown = useCallback(
    (e: React.KeyboardEvent) => {
      if (e.key === 'Enter') handleApply()
    },
    [handleApply]
  )

  const handleQuickModelFilter = useCallback(
    (value: QuickModelFilterValue) => {
      const nextFilters = {
        ...filters,
        model: filters.model === value ? undefined : value,
      }
      setDraftState((prev) => ({ ...prev, filters: nextFilters }))
      applyFilters(nextFilters, logType)
    },
    [applyFilters, filters, logType]
  )

  const hasTypeFilter = isOtherLogs && logType !== LOG_TYPE_ALL_VALUE
  const hasRequestTypeFilter =
    isConsumeLogs && logType !== LOG_TYPE_ALL_VALUE
  const hasAdditionalFilters = isConsumeLogs
    ? !!filters.model ||
      !!filters.group ||
      !!filters.userId ||
      !!filters.channel ||
      hasRequestTypeFilter ||
      !!filters.token ||
      !!filters.username ||
      !!filters.requestId
    : hasTypeFilter

  const sensitiveType = sensitiveVisible ? 'text' : 'password'
  const logTypeItems = useMemo(
    () => {
      const filterSource = isConsumeLogs
        ? REQUEST_TYPE_FILTERS
        : OTHER_TYPE_FILTERS

      return filterSource.map((type) => ({
        value: type.value,
        label: t(type.label),
      }))
    },
    [isConsumeLogs, t]
  )
  const logTypeLabel =
    logTypeItems.find((type) => type.value === logType)?.label ??
    t('All Types')
  const statsBar = (
    <div className='flex flex-wrap items-center gap-2'>
      {isConsumeLogs && <CommonLogsStats />}
      <Tooltip>
        <TooltipTrigger
          render={
            <Button
              variant='ghost'
              size='icon'
              onClick={() => setSensitiveVisible(!sensitiveVisible)}
              aria-label={sensitiveVisible ? t('Hide') : t('Show')}
              className='text-muted-foreground hover:text-foreground size-7'
            />
          }
        >
          {sensitiveVisible ? <Eye /> : <EyeOff />}
        </TooltipTrigger>
        <TooltipContent>
          {sensitiveVisible ? t('Hide') : t('Show')}
        </TooltipContent>
      </Tooltip>
    </div>
  )

  const dateRangeFilter = (
    <LogsFilterField wide>
      <CompactDateTimeRangePicker
        start={filters.startTime}
        end={filters.endTime}
        onChange={({ start, end }) => {
          handleChange('startTime', start)
          handleChange('endTime', end)
        }}
      />
    </LogsFilterField>
  )
  const channelFilter = isAdmin ? (
    <LogsFilterField>
      <LogsFilterSelect
        value={filters.channel}
        fallbackLabel={t('All Channels')}
        options={channelOptions}
        onChange={(value) => handleChange('channel', value)}
      />
    </LogsFilterField>
  ) : null
  const groupFilter = (
    <LogsFilterField>
      <LogsFilterSelect
        value={filters.group}
        fallbackLabel={t('All Groups')}
        options={
          sensitiveVisible
            ? groupOptions
            : groupOptions.map((option) => ({ ...option, label: '••••' }))
        }
        onChange={(value) => handleChange('group', value)}
      />
    </LogsFilterField>
  )
  const userIdFilter = isAdmin ? (
    <LogsFilterField>
      <LogsFilterInput
        placeholder={t('User ID')}
        inputMode='numeric'
        value={filters.userId || ''}
        onChange={(e) => handleChange('userId', e.target.value)}
        onKeyDown={handleKeyDown}
      />
    </LogsFilterField>
  ) : null
  const typeFilter = (
    <LogsFilterField>
      <Select
        items={logTypeItems}
        value={logType}
        onValueChange={(value) => {
          const nextValue =
            value !== null && isLogTypeValue(value) ? value : LOG_TYPE_ALL_VALUE
          setDraftState((prev) => ({ ...prev, logType: nextValue }))
        }}
      >
        <SelectTrigger>
          <SelectValue>{logTypeLabel}</SelectValue>
        </SelectTrigger>
        <SelectContent alignItemWithTrigger={false}>
          <SelectGroup>
            {logTypeItems.map((type) => (
              <SelectItem key={type.value} value={type.value}>
                {type.label}
              </SelectItem>
            ))}
          </SelectGroup>
        </SelectContent>
      </Select>
    </LogsFilterField>
  )
  const identityFilters = (
    <>
      <LogsFilterField>
        <LogsFilterInput
          placeholder={t('Token Name')}
          type={sensitiveType}
          value={filters.token || ''}
          onChange={(e) => handleChange('token', e.target.value)}
          onKeyDown={handleKeyDown}
        />
      </LogsFilterField>
      {isAdmin && (
        <LogsFilterField>
          <LogsFilterInput
            placeholder={t('Username')}
            type={sensitiveType}
            value={filters.username || ''}
            onChange={(e) => handleChange('username', e.target.value)}
            onKeyDown={handleKeyDown}
          />
        </LogsFilterField>
      )}
    </>
  )
  const requestFilters = (
    <LogsFilterField>
      <LogsFilterInput
        placeholder={t('Request ID')}
        value={filters.requestId || ''}
        onChange={(e) => handleChange('requestId', e.target.value)}
        onKeyDown={handleKeyDown}
      />
    </LogsFilterField>
  )
  const quickFilters = (
    <div className='flex flex-wrap items-center gap-1'>
      {QUICK_MODEL_FILTERS.map((filter) => (
        <FilterPill
          key={filter.value}
          active={filters.model === filter.value}
          onClick={() => handleQuickModelFilter(filter.value)}
        >
          <span className='inline-flex items-center gap-1.5'>
            <ProviderFilterIcon
              icon={filter.icon}
              LucideIcon={filter.LucideIcon}
              label={filter.label}
            />
            <span>{t(filter.label)}</span>
          </span>
        </FilterPill>
      ))}
    </div>
  )

  return (
    <LogsFilterToolbar
      table={props.table}
      stats={isConsumeLogs ? statsBar : undefined}
      secondaryActions={isConsumeLogs ? quickFilters : undefined}
      primaryFilters={
        isOtherLogs ? (
          <>
            {dateRangeFilter}
            {typeFilter}
          </>
        ) : (
          <>
            {dateRangeFilter}
            {typeFilter}
            {channelFilter}
            {groupFilter}
            {userIdFilter}
            {identityFilters}
            {requestFilters}
          </>
        )
      }
      mobilePinnedFilters={dateRangeFilter}
      mobileFilters={
        <>
          {isConsumeLogs && quickFilters}
          {isConsumeLogs && channelFilter}
          {isConsumeLogs && typeFilter}
          {isConsumeLogs && groupFilter}
          {isConsumeLogs && userIdFilter}
          {isConsumeLogs && identityFilters}
          {isConsumeLogs && requestFilters}
          {isOtherLogs && typeFilter}
        </>
      }
      mobileFilterCount={
        (isConsumeLogs
          ? [
              filters.channel,
              hasRequestTypeFilter,
              filters.model,
              filters.group,
              filters.userId,
              filters.token,
              isAdmin ? filters.username : undefined,
              filters.requestId,
            ].filter(Boolean).length
          : Number(hasTypeFilter))
      }
      hasActiveFilters={hasAdditionalFilters}
      onSearch={handleApply}
      searchLoading={fetchingLogs > 0}
      onReset={handleReset}
    />
  )
}
