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
<<<<<<< HEAD
import { useQuery, useQueryClient, useIsFetching } from '@tanstack/react-query'
=======
import { useQueryClient, useIsFetching } from '@tanstack/react-query'
>>>>>>> 43591fba77627cf71f40bcf8e520491fe6ca5c5e
import { useNavigate, getRouteApi } from '@tanstack/react-router'
import type { Table } from '@tanstack/react-table'
import { Eye, EyeOff } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { useIsAdmin } from '@/hooks/use-admin'
import { getLobeIcon } from '@/lib/lobe-icon'
import { getRollingDateRange, getStartOfDay } from '@/lib/time'
import { cn } from '@/lib/utils'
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
import {
  getUsageLogChannelOptions,
  getUsageLogGroupOptions,
  getUsageLogModelOptions,
  type UsageLogSelectOption,
} from '../api'
import { LOG_TYPE_ALL_VALUE, LOG_TYPE_FILTERS } from '../constants'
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
<<<<<<< HEAD
const logTypeValues = ['0', '1', '2', '3', '4', '5', '6', '7'] as const
const ALL_FILTER_VALUE = '__all__'
const QUICK_MODEL_FILTERS = [
  { label: 'OpenAI', value: '%gpt%', icon: 'OpenAI.Color' },
  { label: 'Anthropic', value: '%claude%', icon: 'Claude.Color' },
] as const
const QUICK_TIME_FILTERS = [
  { label: '24 Hours', value: '24h' },
  { label: 'Today', value: 'today' },
  { label: '7 Days', value: '7d' },
  { label: '14 Days', value: '14d' },
  { label: '30 Days', value: '30d' },
] as const

type LogTypeValue = (typeof logTypeValues)[number]
type QuickTimeFilterValue = (typeof QUICK_TIME_FILTERS)[number]['value']
=======

type LogTypeValue = (typeof LOG_TYPE_FILTERS)[number]['value']
const logTypeValueSet = new Set<string>(
  LOG_TYPE_FILTERS.map((type) => type.value)
)

type CommonLogDraft = {
  sourceKey: string
  filters: CommonLogFilters
  logType: LogTypeValue
}
>>>>>>> 43591fba77627cf71f40bcf8e520491fe6ca5c5e

function isLogTypeValue(value: string): value is LogTypeValue {
  return logTypeValueSet.has(value)
}

function getLogTypeValue(value: unknown): LogTypeValue {
  return Array.isArray(value) &&
    value.length === 1 &&
    typeof value[0] === 'string' &&
    isLogTypeValue(value[0])
    ? value[0]
    : LOG_TYPE_ALL_VALUE
}

function buildSearchSourceKey(values: {
  startTime?: unknown
  endTime?: unknown
  channel?: unknown
  model?: unknown
  token?: unknown
  group?: unknown
  username?: unknown
  requestId?: unknown
  upstreamRequestId?: unknown
  type?: unknown
}) {
  return [
    values.startTime,
    values.endTime,
    values.channel,
    values.model,
    values.token,
    values.group,
    values.username,
    values.requestId,
    values.upstreamRequestId,
    Array.isArray(values.type) ? values.type.join(',') : values.type,
  ]
    .map((value) => String(value ?? ''))
    .join('\u001f')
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
  const selectOptions = props.value
    ? props.options.some((option) => option.value === props.value)
      ? props.options
      : [{ value: props.value, label: props.value }, ...props.options]
    : props.options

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
          <SelectItem value={ALL_FILTER_VALUE}>{props.fallbackLabel}</SelectItem>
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

function getQuickTimeRange(value: QuickTimeFilterValue): {
  start: Date
  end: Date
} {
  const now = new Date()

  if (value === 'today') {
    return {
      start: getStartOfDay(now),
      end: now,
    }
  }

  const daysByValue: Record<Exclude<QuickTimeFilterValue, 'today'>, number> = {
    '24h': 1,
    '7d': 7,
    '14d': 14,
    '30d': 30,
  }

  return getRollingDateRange(daysByValue[value], now)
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

function ProviderFilterIcon(props: { icon: string; label: string }) {
  return (
    <span
      className='inline-flex size-3.5 shrink-0 items-center justify-center'
      title={props.label}
      aria-label={props.label}
    >
      {getLobeIcon(props.icon, 14)}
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

<<<<<<< HEAD
  const routeState = useMemo(() => {
    const { start, end } = getDefaultTimeRange()
    const nextFilters: CommonLogFilters = {
=======
  const searchState = useMemo<CommonLogDraft>(() => {
    const { start, end } = getDefaultTimeRange()
    const sourceValues = {
      startTime: searchParams.startTime,
      endTime: searchParams.endTime,
      channel: searchParams.channel,
      model: searchParams.model,
      token: searchParams.token,
      group: searchParams.group,
      username: searchParams.username,
      requestId: searchParams.requestId,
      upstreamRequestId: searchParams.upstreamRequestId,
      type: searchParams.type,
    }
    const filters: CommonLogFilters = {
>>>>>>> 43591fba77627cf71f40bcf8e520491fe6ca5c5e
      startTime: searchParams.startTime
        ? new Date(searchParams.startTime)
        : start,
      endTime: searchParams.endTime ? new Date(searchParams.endTime) : end,
      channel: searchParams.channel || undefined,
      model: searchParams.model || undefined,
      token: searchParams.token || undefined,
      group: searchParams.group || undefined,
      username: searchParams.username || undefined,
      requestId: searchParams.requestId || undefined,
      upstreamRequestId: searchParams.upstreamRequestId || undefined,
    }
<<<<<<< HEAD

    const typeArr = searchParams.type
    const parsedLogType =
      Array.isArray(typeArr) &&
      typeArr.length === 1 &&
      isLogTypeValue(typeArr[0])
        ? typeArr[0]
        : LOG_TYPE_ALL_VALUE
    const nextLogType =
      props.logCategory === 'other' &&
      (parsedLogType === '2' || parsedLogType === '5')
        ? LOG_TYPE_ALL_VALUE
        : parsedLogType

    return {
      key: [
        nextFilters.startTime?.getTime(),
        nextFilters.endTime?.getTime(),
        nextFilters.channel,
        nextFilters.model,
        nextFilters.token,
        nextFilters.group,
        nextFilters.username,
        nextFilters.requestId,
        nextFilters.upstreamRequestId,
        nextLogType,
        props.logCategory,
      ].join('|'),
      filters: nextFilters,
      logType: nextLogType,
=======
    return {
      sourceKey: buildSearchSourceKey(sourceValues),
      filters,
      logType: getLogTypeValue(searchParams.type),
>>>>>>> 43591fba77627cf71f40bcf8e520491fe6ca5c5e
    }
  }, [
    searchParams.startTime,
    searchParams.endTime,
    searchParams.channel,
    searchParams.model,
    searchParams.token,
    searchParams.group,
    searchParams.username,
    searchParams.requestId,
    searchParams.upstreamRequestId,
    searchParams.type,
    props.logCategory,
  ])
<<<<<<< HEAD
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
  const { data: modelOptions = [] } = useQuery({
    queryKey: ['usage-log-filter-options', 'models', isAdmin],
    queryFn: () => getUsageLogModelOptions(isAdmin),
    staleTime: 5 * 60 * 1000,
  })

  const handleChange = useCallback(
    (field: keyof CommonLogFilters, value: Date | string | undefined) => {
      setDraftState((prev) => ({
        ...prev,
        filters: { ...prev.filters, [field]: value },
      }))
=======
  const [draft, setDraft] = useState<CommonLogDraft>(() => searchState)
  const activeDraft =
    draft.sourceKey === searchState.sourceKey ? draft : searchState
  const filters = activeDraft.filters
  const logType = activeDraft.logType

  const handleChange = useCallback(
    (field: keyof CommonLogFilters, value: Date | string | undefined) => {
      setDraft((current) => {
        const base =
          current.sourceKey === searchState.sourceKey ? current : searchState
        return {
          sourceKey: searchState.sourceKey,
          filters: { ...base.filters, [field]: value },
          logType: base.logType,
        }
      })
>>>>>>> 43591fba77627cf71f40bcf8e520491fe6ca5c5e
    },
    [searchState]
  )

  const applyFilters = useCallback(
    (nextFilters: CommonLogFilters, nextLogType: LogTypeValue) => {
      const filterParams = buildSearchParams(nextFilters, props.logCategory)
      navigate({
        to: '/usage-logs/$section',
        params: { section: props.logCategory },
        search: {
          ...filterParams,
          ...(isOtherLogs ? { type: [nextLogType] } : {}),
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
<<<<<<< HEAD
    setDraftState({
      key: '',
=======
    const resetSearch = {
      type: [LOG_TYPE_ALL_VALUE],
      startTime: start.getTime(),
      endTime: end.getTime(),
    }
    setDraft({
      sourceKey: buildSearchSourceKey(resetSearch),
>>>>>>> 43591fba77627cf71f40bcf8e520491fe6ca5c5e
      filters: resetFilters,
      logType: LOG_TYPE_ALL_VALUE,
    })

    navigate({
      to: '/usage-logs/$section',
      params: { section: props.logCategory },
      search: {
        page: 1,
<<<<<<< HEAD
        ...(isOtherLogs ? { type: [LOG_TYPE_ALL_VALUE] } : {}),
        startTime: start.getTime(),
        endTime: end.getTime(),
=======
        ...resetSearch,
>>>>>>> 43591fba77627cf71f40bcf8e520491fe6ca5c5e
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
    (value: string) => {
      const nextFilters = {
        ...filters,
        model: filters.model === value ? undefined : value,
      }
      setDraftState((prev) => ({ ...prev, filters: nextFilters }))
      applyFilters(nextFilters, logType)
    },
    [applyFilters, filters, logType]
  )

  const handleQuickTimeFilter = useCallback(
    (value: QuickTimeFilterValue) => {
      const { start, end } = getQuickTimeRange(value)
      const nextFilters = {
        ...filters,
        startTime: start,
        endTime: end,
      }
      setDraftState((prev) => ({ ...prev, filters: nextFilters }))
      applyFilters(nextFilters, logType)
    },
    [applyFilters, filters, logType]
  )

  const hasExpandedFilters =
    isConsumeLogs &&
    (!!filters.token ||
      !!filters.username ||
      !!filters.requestId ||
      !!filters.upstreamRequestId)

  const hasTypeFilter = isOtherLogs && logType !== LOG_TYPE_ALL_VALUE
  const hasAdditionalFilters = isConsumeLogs
    ? !!filters.model ||
      !!filters.group ||
      !!filters.channel ||
      hasExpandedFilters
    : hasTypeFilter

  const expandedFilterCount = [
    isConsumeLogs ? filters.token : undefined,
    isConsumeLogs && isAdmin ? filters.username : undefined,
    isConsumeLogs ? filters.requestId : undefined,
    isConsumeLogs ? filters.upstreamRequestId : undefined,
  ].filter(Boolean).length
  const sensitiveType = sensitiveVisible ? 'text' : 'password'
  const logTypeItems = useMemo(
    () =>
      LOG_TYPE_FILTERS.filter(
        (type) =>
          !isOtherLogs ||
          (type.value !== '2' && type.value !== '5')
      ).map((type) => ({
        value: type.value,
        label: t(type.label),
      })),
    [isOtherLogs, t]
  )
  const logTypeLabel =
    logTypeItems.find((type) => type.value === logType)?.label ?? t('All Types')
  const modelSelectOptions = useMemo(
    () => [
      ...QUICK_MODEL_FILTERS.map((filter) => ({
        value: filter.value,
        label: t(filter.label),
      })),
      ...modelOptions,
    ],
    [modelOptions, t]
  )
  const activeQuickTimeFilter = useMemo(() => {
    if (!filters.startTime || !filters.endTime) return null

    const startMs = filters.startTime.getTime()
    const endMs = filters.endTime.getTime()
    const tolerance = 90 * 1000

    return (
      QUICK_TIME_FILTERS.find((filter) => {
        const range = getQuickTimeRange(filter.value)
        return (
          Math.abs(startMs - range.start.getTime()) <= tolerance &&
          Math.abs(endMs - range.end.getTime()) <= tolerance
        )
      })?.value ?? null
    )
  }, [filters.startTime, filters.endTime])

  const statsBar = (
    <div className='flex flex-wrap items-center gap-2'>
<<<<<<< HEAD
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
=======
      <CommonLogsStats />
>>>>>>> 43591fba77627cf71f40bcf8e520491fe6ca5c5e
    </div>
  )
  const sensitiveToggle = (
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
  const modelFilter = (
    <LogsFilterField>
      <LogsFilterSelect
        value={filters.model}
        fallbackLabel={t('All Models')}
        options={modelSelectOptions}
        onChange={(value) => handleChange('model', value)}
      />
    </LogsFilterField>
  )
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
  const typeFilter = (
    <LogsFilterField>
      <Select
        items={logTypeItems}
        value={logType}
        onValueChange={(value) => {
<<<<<<< HEAD
          const nextValue =
            value !== null && isLogTypeValue(value) ? value : LOG_TYPE_ALL_VALUE
          setDraftState((prev) => ({ ...prev, logType: nextValue }))
=======
          const nextLogType =
            value !== null && isLogTypeValue(value) ? value : LOG_TYPE_ALL_VALUE
          setDraft((current) => {
            const base =
              current.sourceKey === searchState.sourceKey
                ? current
                : searchState
            return {
              sourceKey: searchState.sourceKey,
              filters: base.filters,
              logType: nextLogType,
            }
          })
>>>>>>> 43591fba77627cf71f40bcf8e520491fe6ca5c5e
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
    <>
      <LogsFilterField>
        <LogsFilterInput
          placeholder={t('Request ID')}
          value={filters.requestId || ''}
          onChange={(e) => handleChange('requestId', e.target.value)}
          onKeyDown={handleKeyDown}
        />
      </LogsFilterField>
      <LogsFilterField>
        <LogsFilterInput
          placeholder={t('Upstream Request ID')}
          value={filters.upstreamRequestId || ''}
          onChange={(e) => handleChange('upstreamRequestId', e.target.value)}
          onKeyDown={handleKeyDown}
        />
      </LogsFilterField>
    </>
  )
  const advancedFilters = (
    <>
      {isConsumeLogs && identityFilters}
      {requestFilters}
    </>
  )
  const quickTimeFilters = (
    <LogsFilterField wide>
      <div className='flex flex-wrap items-center gap-1'>
        {QUICK_TIME_FILTERS.map((filter) => (
          <FilterPill
            key={filter.value}
            active={activeQuickTimeFilter === filter.value}
            onClick={() => handleQuickTimeFilter(filter.value)}
          >
            {t(filter.label)}
          </FilterPill>
        ))}
      </div>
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
            <ProviderFilterIcon icon={filter.icon} label={filter.label} />
            <span>{t(filter.label)}</span>
          </span>
        </FilterPill>
      ))}
    </div>
  )

  return (
    <LogsFilterToolbar
      table={props.table}
<<<<<<< HEAD
      stats={isConsumeLogs ? statsBar : undefined}
      secondaryActions={isConsumeLogs ? quickFilters : undefined}
=======
      stats={statsBar}
      actionStart={sensitiveToggle}
>>>>>>> 43591fba77627cf71f40bcf8e520491fe6ca5c5e
      primaryFilters={
        isOtherLogs ? (
          <>
            {dateRangeFilter}
            {typeFilter}
          </>
        ) : (
          <>
            {dateRangeFilter}
            {quickTimeFilters}
            {channelFilter}
            {modelFilter}
            {groupFilter}
          </>
        )
      }
      advancedFilters={isConsumeLogs ? advancedFilters : undefined}
      mobilePinnedFilters={dateRangeFilter}
      mobileFilters={
        <>
          {isConsumeLogs && quickTimeFilters}
          {isConsumeLogs && quickFilters}
          {isConsumeLogs && channelFilter}
          {isConsumeLogs && modelFilter}
          {isConsumeLogs && groupFilter}
          {isOtherLogs && typeFilter}
          {isConsumeLogs && advancedFilters}
        </>
      }
      mobileFilterCount={
        (isConsumeLogs
          ? [filters.channel, filters.model, filters.group].filter(Boolean)
              .length
          : Number(hasTypeFilter)) + expandedFilterCount
      }
      hasAdvancedActiveFilters={hasExpandedFilters}
      advancedFilterCount={expandedFilterCount}
      hasActiveFilters={hasAdditionalFilters}
      onSearch={handleApply}
      searchLoading={fetchingLogs > 0}
      onReset={handleReset}
    />
  )
}
