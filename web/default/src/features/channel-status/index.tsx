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
import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Activity, CheckCircle2, Clock3, Radio, Timer } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import dayjs from '@/lib/dayjs'
import { getLobeIcon } from '@/lib/lobe-icon'
import { cn } from '@/lib/utils'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from '@/components/ui/tooltip'
import { getChannelTypeIcon } from '@/features/channels/lib/channel-utils'
import { getChannelStatus } from './api'
import type {
  ChannelStatusFamily,
  ChannelStatusItem,
  ChannelStatusRangeValue,
  ChannelStatusSummary,
} from './types'

const RANGE_OPTIONS = [
  { value: '1h', labelKey: '1 Hour', seconds: 3600 },
  { value: '3h', labelKey: '3 Hours', seconds: 3 * 3600 },
  { value: '1d', labelKey: '1 Day', seconds: 24 * 3600 },
  { value: '7d', labelKey: '7 Days', seconds: 7 * 24 * 3600 },
  { value: '15d', labelKey: '15 Days', seconds: 15 * 24 * 3600 },
] as const satisfies ReadonlyArray<{
  value: ChannelStatusRangeValue
  labelKey: string
  seconds: number
}>

const FAMILY_META: Record<
  ChannelStatusFamily,
  { title: string; icon: string }
> = {
  gpt: {
    title: 'GPT',
    icon: 'OpenAI.Color',
  },
  anthropic: {
    title: 'Anthropic',
    icon: 'Claude.Color',
  },
}

function getRangeTimestamps(range: ChannelStatusRangeValue) {
  const now = Math.floor(Date.now() / 1000)
  const option = RANGE_OPTIONS.find((it) => it.value === range)
  return {
    start_timestamp: now - (option?.seconds ?? 3600),
    end_timestamp: now,
  }
}

function formatLatency(value: number) {
  if (!value || value <= 0) return '--'
  if (value >= 1000) return `${(value / 1000).toFixed(2)} s`
  return `${value} ms`
}

function formatPercent(value: number) {
  if (!Number.isFinite(value)) return '--'
  return `${value.toFixed(2)}%`
}

function formatTime(ts: number) {
  if (!ts) return '--'
  return dayjs.unix(ts).format('YYYY-MM-DD HH:mm:ss')
}

function getSummaryForFamily(
  summaries: ChannelStatusSummary[] | undefined,
  family: ChannelStatusFamily
) {
  return (
    summaries?.find((summary) => summary.family === family) ?? {
      family,
      total: 0,
      healthy: 0,
      degraded: 0,
      no_data: 0,
      request_count: 0,
      success_count: 0,
      error_count: 0,
    }
  )
}

function HistoryBar({ item }: { item: ChannelStatusItem }) {
  const { t } = useTranslation()
  return (
    <div className='flex items-end gap-1'>
      {item.history.map((bucket, idx) => {
        const hasData = bucket.request_count > 0
        const ok = hasData && bucket.error_count === 0
        const mixed =
          hasData && bucket.error_count > 0 && bucket.success_count > 0
        const className = hasData
          ? mixed
            ? 'bg-amber-500'
            : ok
              ? 'bg-emerald-500'
              : 'bg-rose-500'
          : 'bg-muted'
        return (
          <Tooltip key={`${bucket.start_ts}-${idx}`}>
            <TooltipTrigger
              render={
                <div
                  className={cn(
                    'h-6 min-w-1.5 flex-1 rounded-full sm:h-7',
                    className
                  )}
                />
              }
            />
            <TooltipContent>
              <div className='space-y-1 text-xs'>
                <div>
                  {formatTime(bucket.start_ts)} - {formatTime(bucket.end_ts)}
                </div>
                <div>
                  {t('Requests')}: {bucket.request_count}
                </div>
                <div>
                  {t('Success')}: {bucket.success_count}
                </div>
                <div>
                  {t('Errors')}: {bucket.error_count}
                </div>
              </div>
            </TooltipContent>
          </Tooltip>
        )
      })}
    </div>
  )
}

function ChannelCard({ item }: { item: ChannelStatusItem }) {
  const { t } = useTranslation()
  const iconName = `${getChannelTypeIcon(item.channel_type)}.Color`
  const metricItems = [
    {
      icon: Activity,
      label: t('First Token Latency'),
      value: formatLatency(item.first_token_latency_ms),
      valueClassName: 'text-foreground',
      helper: '',
    },
    {
      icon: Clock3,
      label: t('Latest Request'),
      value: formatTime(item.last_request_at),
      valueClassName: 'text-foreground text-sm',
      helper: '',
    },
    {
      icon: CheckCircle2,
      label: t('Availability'),
      value:
        item.request_count === 0 ? '--' : formatPercent(item.availability_rate),
      valueClassName: 'text-emerald-600',
      helper:
        item.request_count === 0
          ? t('No Data')
          : `${item.success_count}/${item.request_count} ${t('successful')}`,
    },
    {
      icon: Timer,
      label: t('Recent Success Rate'),
      value: item.request_count === 0 ? '--' : formatPercent(item.success_rate),
      valueClassName: 'text-blue-600',
      helper: `${item.error_count} ${t('errors')}`,
    },
  ]

  return (
    <div className='bg-background rounded-xl border p-4 shadow-sm sm:p-5'>
      <div className='flex items-start justify-between gap-3'>
        <div className='flex min-w-0 items-center gap-3'>
          <div className='bg-muted/70 flex size-10 shrink-0 items-center justify-center rounded-lg'>
            {getLobeIcon(iconName, 24)}
          </div>
          <div className='min-w-0'>
            <h3 className='truncate text-base font-semibold'>
              {item.channel_name || `#${item.channel_id}`}
            </h3>
            <div className='text-muted-foreground mt-0.5 flex flex-wrap items-center gap-x-2 gap-y-0.5 text-xs'>
              <span>#{item.channel_id}</span>
              <span>{item.channel_type_name}</span>
              {item.group && <span>{item.group}</span>}
            </div>
          </div>
        </div>
        <div
          className={cn(
            'rounded-full px-2 py-1 text-xs font-semibold',
            item.request_count === 0
              ? 'bg-muted text-muted-foreground'
              : item.success_rate >= 99
                ? 'bg-emerald-50 text-emerald-700 dark:bg-emerald-950/40 dark:text-emerald-300'
                : 'bg-amber-50 text-amber-700 dark:bg-amber-950/40 dark:text-amber-300'
          )}
        >
          {item.request_count === 0
            ? t('No Data')
            : formatPercent(item.success_rate)}
        </div>
      </div>

      <div className='mt-4 grid grid-cols-2 gap-2 border-y py-3 lg:grid-cols-4'>
        {metricItems.map((metric) => {
          const Icon = metric.icon
          return (
            <div key={metric.label} className='min-w-0 rounded-lg p-2'>
              <div className='text-muted-foreground flex items-center gap-1.5 text-xs font-medium'>
                <Icon className='size-3.5 shrink-0' />
                <span className='truncate'>{metric.label}</span>
              </div>
              <div
                className={cn(
                  'mt-1 truncate font-mono text-xl font-bold tracking-tight',
                  metric.valueClassName
                )}
                title={metric.value}
              >
                {metric.value}
              </div>
              {metric.helper && (
                <div className='text-muted-foreground mt-0.5 truncate text-xs'>
                  {metric.helper}
                </div>
              )}
            </div>
          )
        })}
      </div>

      <div className='mt-4'>
        <div className='text-muted-foreground mb-2 flex items-center justify-between text-xs font-semibold'>
          <span>{t('Past')}</span>
          <span>{t('Now')}</span>
        </div>
        <HistoryBar item={item} />
      </div>
    </div>
  )
}

function FamilySection(props: {
  family: ChannelStatusFamily
  items: ChannelStatusItem[]
  summary: ChannelStatusSummary
}) {
  const { t } = useTranslation()
  const meta = FAMILY_META[props.family]
  return (
    <section className='space-y-3'>
      <div className='flex flex-wrap items-center justify-between gap-2'>
        <div className='flex items-center gap-2'>
          <span className='bg-background flex size-8 items-center justify-center rounded-lg border'>
            {getLobeIcon(meta.icon, 20)}
          </span>
          <div>
            <h2 className='text-base font-semibold'>{meta.title}</h2>
            <p className='text-muted-foreground text-xs'>
              {t('{{count}} enabled channels', { count: props.summary.total })}
            </p>
          </div>
        </div>
        <div className='text-muted-foreground flex flex-wrap items-center gap-3 text-xs'>
          <span className='flex items-center gap-1'>
            <CheckCircle2 className='size-3.5 text-emerald-600' />
            {props.summary.healthy} {t('healthy')}
          </span>
          <span>
            {props.summary.degraded} {t('degraded')}
          </span>
          <span>
            {props.summary.no_data} {t('no data')}
          </span>
        </div>
      </div>
      {props.items.length === 0 ? (
        <div className='text-muted-foreground rounded-xl border border-dashed py-10 text-center text-sm'>
          {t('No enabled channels in this family.')}
        </div>
      ) : (
        <div className='grid gap-3 xl:grid-cols-2'>
          {props.items.map((item) => (
            <ChannelCard key={item.channel_id} item={item} />
          ))}
        </div>
      )}
    </section>
  )
}

function ChannelStatusSkeleton() {
  return (
    <div className='grid gap-3 xl:grid-cols-2'>
      {Array.from({ length: 4 }).map((_, idx) => (
        <div key={idx} className='rounded-xl border p-5'>
          <div className='flex items-center gap-3'>
            <Skeleton className='size-10 rounded-lg' />
            <div className='space-y-2'>
              <Skeleton className='h-5 w-40' />
              <Skeleton className='h-3 w-28' />
            </div>
          </div>
          <div className='mt-4 grid grid-cols-2 gap-3'>
            <Skeleton className='h-24 rounded-lg' />
            <Skeleton className='h-24 rounded-lg' />
          </div>
          <Skeleton className='mt-4 h-28 rounded-lg' />
        </div>
      ))}
    </div>
  )
}

export function ChannelStatus() {
  const { t } = useTranslation()
  const [range, setRange] = useState<ChannelStatusRangeValue>('1h')
  const { data, isLoading, isFetching } = useQuery({
    queryKey: ['channel-status', range],
    queryFn: async () => {
      const timestamps = getRangeTimestamps(range)
      const result = await getChannelStatus(timestamps)
      if (!result.success) {
        throw new Error(result.message || 'Failed to load channel status')
      }
      return result.data
    },
    refetchInterval: 60_000,
  })

  const items = [...(data?.items ?? [])].sort((a, b) => {
    const availabilityDiff = b.availability_rate - a.availability_rate
    if (availabilityDiff !== 0) return availabilityDiff
    const requestDiff = b.request_count - a.request_count
    if (requestDiff !== 0) return requestDiff
    return a.channel_id - b.channel_id
  })
  const gptItems = items.filter((item) => item.family === 'gpt')
  const anthropicItems = items.filter((item) => item.family === 'anthropic')

  return (
    <div className='space-y-4'>
      <div className='bg-background rounded-xl border px-4 py-3 shadow-sm'>
        <div className='flex flex-wrap items-center justify-between gap-3'>
          <div className='text-muted-foreground flex flex-wrap items-center gap-x-4 gap-y-1 text-sm'>
            <span className='flex items-center gap-1.5'>
              <Radio className='size-4' />
              {t('{{count}} monitored channels', { count: items.length })}
            </span>
            <span className='flex items-center gap-1.5'>
              <Timer className='size-4' />
              {t('Based on request logs')}
            </span>
            {isFetching && !isLoading ? (
              <span className='text-primary'>{t('Refreshing...')}</span>
            ) : null}
          </div>
          <div className='bg-muted/60 flex max-w-full flex-wrap items-center gap-1 rounded-lg p-1'>
            {RANGE_OPTIONS.map((option) => (
              <Button
                key={option.value}
                type='button'
                size='sm'
                variant='ghost'
                onClick={() => setRange(option.value)}
                className={cn(
                  'text-muted-foreground h-8 px-3 text-sm font-medium',
                  range === option.value &&
                    'bg-primary text-primary-foreground hover:bg-primary hover:text-primary-foreground shadow-sm'
                )}
              >
                {t(option.labelKey)}
              </Button>
            ))}
          </div>
        </div>
      </div>

      {isLoading ? (
        <ChannelStatusSkeleton />
      ) : (
        <div className='space-y-6'>
          <FamilySection
            family='gpt'
            items={gptItems}
            summary={getSummaryForFamily(data?.summaries, 'gpt')}
          />
          <FamilySection
            family='anthropic'
            items={anthropicItems}
            summary={getSummaryForFamily(data?.summaries, 'anthropic')}
          />
        </div>
      )}
    </div>
  )
}
