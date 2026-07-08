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
import {
  Activity,
  Clock3,
  Gauge,
  HeartPulse,
  KeyRound,
  RefreshCw,
  Users,
  WalletCards,
  type LucideIcon,
} from 'lucide-react'
import { useCallback, useEffect, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { getDashboardStats } from '@/features/dashboard/api'
import type {
  DashboardModelUsageStats,
  DashboardStats,
  DashboardUserUsageStats,
} from '@/features/dashboard/types'
import { getCommonHeaders } from '@/lib/api'
import {
  formatCompactNumber,
  formatCurrencyUSD,
  formatNumber,
  formatQuota,
  formatTokens,
} from '@/lib/format'
import { formatCurrencyFromUSD, formatQuotaWithCurrency } from '@/lib/currency'
import { cn } from '@/lib/utils'
import { Button } from '@/components/ui/button'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { PanelWrapper } from '../ui/panel-wrapper'

const REALTIME_STATS_REFRESH_MS = 60000
const REALTIME_STATS_STREAM_INTERVAL_SECONDS = 60

type RealtimeStatMetricTone = 'destructive' | 'muted' | 'success' | 'warning'

type RealtimeStatMetric = {
  label: string
  value: string
  fullValue?: string
  primary?: boolean
  tone?: RealtimeStatMetricTone
}

type RealtimeStatCardConfig = {
  title: string
  icon: LucideIcon
  metrics: RealtimeStatMetric[]
}

const METRIC_TONE_CLASSES: Record<RealtimeStatMetricTone, string> = {
  destructive: 'text-destructive',
  muted: 'text-muted-foreground',
  success: 'text-success',
  warning: 'text-warning',
}

function successRate(stats?: DashboardStats | null) {
  if (!stats || stats.today_requests <= 0) return null
  return (stats.success_requests / stats.today_requests) * 100
}

function formatPercentValue(value: number | null | undefined) {
  if (value == null || !Number.isFinite(value)) return '-'
  return `${value.toFixed(2)}%`
}

function formatCompactCurrencyUSD(value: number | null | undefined) {
  return formatCurrencyFromUSD(value == null ? null : value, { compact: true })
}

function formatCompactQuota(quota: number | null | undefined) {
  return formatQuotaWithCurrency(quota == null ? null : quota, {
    compact: true,
    digitsLarge: 2,
    digitsSmall: 4,
  })
}

function formatUpdatedAt(value?: string) {
  if (!value) return '-'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return date.toLocaleString()
}

function parseSseDataPayload(payload: string): DashboardStats | null {
  const trimmed = payload.trim()
  if (!trimmed) return null

  try {
    const parsed = JSON.parse(trimmed) as DashboardStats | string
    if (typeof parsed === 'string') {
      return JSON.parse(parsed) as DashboardStats
    }
    return parsed
  } catch {
    return null
  }
}

function parseSseBlock(block: string): DashboardStats | null {
  const data = block
    .split('\n')
    .filter((line) => line.startsWith('data:'))
    .map((line) => line.slice(5).trimStart())
    .join('\n')

  return parseSseDataPayload(data)
}

async function readDashboardStatsStream(
  signal: AbortSignal,
  onStats: (stats: DashboardStats) => void
) {
  const response = await fetch(
    `/api/dashboard/stats/stream?interval=${REALTIME_STATS_STREAM_INTERVAL_SECONDS}`,
    {
      credentials: 'include',
      headers: getCommonHeaders(),
      signal,
    }
  )

  if (!response.ok || !response.body) {
    throw new Error(`Dashboard stats stream failed: ${response.status}`)
  }

  const reader = response.body.getReader()
  const decoder = new TextDecoder()
  let buffer = ''

  while (true) {
    const { value, done } = await reader.read()
    if (done) break

    buffer += decoder.decode(value, { stream: true })
    const blocks = buffer.split(/\r?\n\r?\n/)
    buffer = blocks.pop() ?? ''

    for (const block of blocks) {
      const stats = parseSseBlock(block)
      if (stats) onStats(stats)
    }
  }
}

function CompactRealtimeStatCard(props: {
  card: RealtimeStatCardConfig
  error: boolean
  loading: boolean
}) {
  const Icon = props.card.icon
  const metrics = props.card.metrics
  const gridCols = metrics.length >= 4 ? 'grid-cols-4' : 'grid-cols-3'

  return (
    <div className='console-panel p-4 sm:p-5'>
      <div className={cn('grid items-start gap-3', gridCols)}>
        {metrics.map((metric, index) => (
          <div key={`${props.card.title}-${metric.label}`} className='min-w-0'>
            <div
              title={props.error ? undefined : (metric.fullValue ?? metric.value)}
              className={cn(
                'truncate font-mono text-lg leading-tight font-semibold tabular-nums',
                metric.primary && 'text-xl sm:text-2xl',
                metric.tone && METRIC_TONE_CLASSES[metric.tone],
                props.loading && !props.error && 'animate-pulse',
                props.error && 'text-muted-foreground'
              )}
            >
              {props.error ? '-' : metric.value}
            </div>
            <div
              className={cn(
                'text-muted-foreground mt-1 flex min-w-0 items-center gap-1 text-xs font-medium',
                index === 0 && 'text-foreground'
              )}
            >
              {index === 0 && (
                <Icon
                  className='text-muted-foreground/70 size-3.5 shrink-0'
                  aria-hidden='true'
                />
              )}
              <span className='truncate' title={metric.label}>
                {metric.label}
              </span>
            </div>
          </div>
        ))}
      </div>
    </div>
  )
}

function UsageRow(props: {
  label: string
  value: string
  description: string
  valueClassName?: string
}) {
  return (
    <div className='flex items-center justify-between gap-3 border-b py-3 last:border-b-0'>
      <div className='flex min-w-0 items-baseline gap-2'>
        <span className='shrink-0 text-sm font-medium'>{props.label}</span>
        <span className='text-muted-foreground truncate text-xs'>
          {props.description}
        </span>
      </div>
      <div
        className={cn(
          'shrink-0 font-mono text-sm font-semibold tabular-nums',
          props.valueClassName
        )}
      >
        {props.value}
      </div>
    </div>
  )
}

function ModelsRankingTable(props: {
  models: DashboardModelUsageStats[]
  loading: boolean
}) {
  const { t } = useTranslation()
  const hasData = props.models.length > 0

  return (
    <PanelWrapper
      title={t('Top Models')}
      description={t('Top 5 models by request count today.')}
      loading={props.loading}
      empty={!props.loading && !hasData}
      emptyMessage={t('No model ranking data')}
      height='h-72'
      contentClassName='p-0'
    >
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>{t('Model')}</TableHead>
            <TableHead className='text-right'>{t('Requests')}</TableHead>
            <TableHead className='text-right'>{t('Quota')}</TableHead>
            <TableHead className='text-right'>{t('Cost')}</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {props.models.map((model) => (
            <TableRow key={model.model_name}>
              <TableCell>
                <span className='block max-w-[16rem] truncate font-mono font-medium'>
                  {model.model_name}
                </span>
              </TableCell>
              <TableCell className='text-right font-mono'>
                {formatNumber(model.request_count)}
              </TableCell>
              <TableCell className='text-right font-mono'>
                {formatQuota(model.quota_used)}
              </TableCell>
              <TableCell className='text-right font-mono'>
                {formatCurrencyUSD(model.cost)}
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </PanelWrapper>
  )
}

function UsersRankingTable(props: {
  users: DashboardUserUsageStats[]
  loading: boolean
}) {
  const { t } = useTranslation()
  const hasData = props.users.length > 0

  return (
    <PanelWrapper
      title={t('Top Users')}
      description={t('Top 10 users by request count today.')}
      loading={props.loading}
      empty={!props.loading && !hasData}
      emptyMessage={t('No user ranking data')}
      height='h-72'
      contentClassName='p-0'
    >
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>{t('User')}</TableHead>
            <TableHead className='text-right'>{t('Requests')}</TableHead>
            <TableHead className='text-right'>{t('Quota')}</TableHead>
            <TableHead className='text-right'>{t('Cost')}</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {props.users.map((user) => (
            <TableRow key={user.user_id}>
              <TableCell>
                <div className='flex min-w-0 items-center gap-2'>
                  <span className='truncate font-medium'>{user.username}</span>
                  <span className='text-muted-foreground shrink-0 font-mono text-xs'>
                    #{user.user_id}
                  </span>
                </div>
              </TableCell>
              <TableCell className='text-right font-mono'>
                {formatNumber(user.request_count)}
              </TableCell>
              <TableCell className='text-right font-mono'>
                {formatQuota(user.quota_used)}
              </TableCell>
              <TableCell className='text-right font-mono'>
                {formatCurrencyUSD(user.cost)}
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </PanelWrapper>
  )
}

export function RealtimeStatsDashboard() {
  const { t } = useTranslation()
  const [streamStats, setStreamStats] = useState<DashboardStats | null>(null)
  const [streamError, setStreamError] = useState(false)
  const statsQuery = useQuery({
    queryKey: ['dashboard', 'realtime-stats'],
    queryFn: () => getDashboardStats(),
    refetchInterval: streamError ? REALTIME_STATS_REFRESH_MS : false,
    staleTime: 0,
    retry: 1,
  })
  const { refetch } = statsQuery

  useEffect(() => {
    const controller = new AbortController()

    readDashboardStatsStream(controller.signal, (nextStats) => {
      setStreamStats(nextStats)
      setStreamError(false)
    }).catch((err: unknown) => {
      if (!controller.signal.aborted && err) {
        setStreamError(true)
      }
    })

    return () => controller.abort()
  }, [])

  const handleRefresh = useCallback(() => {
    void refetch()
      .then((result) => {
        if (result.data?.data) {
          setStreamStats(result.data.data)
        }
      })
      .catch(() => {
        setStreamError(true)
      })
  }, [refetch])

  const stats = streamStats ?? statsQuery.data?.data
  const loading = !stats && statsQuery.isLoading
  const error = !stats && (statsQuery.isError || streamError)
  const rate = successRate(stats)

  const cards: RealtimeStatCardConfig[] = [
    {
      title: t('Users'),
      icon: Users,
      metrics: [
        {
          label: t('Users'),
          value: formatCompactNumber(stats?.total_users),
          fullValue: formatNumber(stats?.total_users),
          primary: true,
        },
        {
          label: t('New Today'),
          value: formatCompactNumber(stats?.today_new_users),
          fullValue: formatNumber(stats?.today_new_users),
          tone: 'muted' as const,
        },
        {
          label: t('Active Today'),
          value: formatCompactNumber(stats?.active_users),
          fullValue: formatNumber(stats?.active_users),
          tone: 'success' as const,
        },
        {
          label: t('Disabled'),
          value: formatCompactNumber(stats?.disabled_users),
          fullValue: formatNumber(stats?.disabled_users),
          tone: 'muted' as const,
        },
      ],
    },
    {
      title: t('Tokens'),
      icon: KeyRound,
      metrics: [
        {
          label: t('Tokens'),
          value: formatCompactNumber(stats?.total_tokens),
          fullValue: formatNumber(stats?.total_tokens),
          primary: true,
        },
        {
          label: t('Active'),
          value: formatCompactNumber(stats?.active_tokens),
          fullValue: formatNumber(stats?.active_tokens),
          tone: 'success' as const,
        },
        {
          label: t('Exhausted'),
          value: formatCompactNumber(stats?.exhausted_tokens),
          fullValue: formatNumber(stats?.exhausted_tokens),
          tone: 'warning' as const,
        },
      ],
    },
    {
      title: t('Requests'),
      icon: Activity,
      metrics: [
        {
          label: t('Requests'),
          value: formatCompactNumber(stats?.today_requests),
          fullValue: formatNumber(stats?.today_requests),
          primary: true,
        },
        {
          label: t('Current Hour'),
          value: formatCompactNumber(stats?.hourly_requests),
          fullValue: formatNumber(stats?.hourly_requests),
          tone: 'muted' as const,
        },
        {
          label: t('Success Rate'),
          value: formatPercentValue(rate),
          fullValue: formatPercentValue(rate),
          tone: rate != null && rate >= 95 ? 'success' : 'warning',
        },
        {
          label: t('Failed Today'),
          value: formatCompactNumber(stats?.failed_requests),
          fullValue: formatNumber(stats?.failed_requests),
          tone: stats?.failed_requests ? 'destructive' : 'muted',
        },
      ],
    },
    {
      title: t('Quota'),
      icon: WalletCards,
      metrics: [
        {
          label: t('Remaining quota'),
          value: formatCompactQuota(stats?.remaining_quota),
          fullValue: formatQuota(stats?.remaining_quota ?? 0),
          primary: true,
        },
        {
          label: t('Used'),
          value: formatCompactQuota(stats?.used_quota),
          fullValue: formatQuota(stats?.used_quota ?? 0),
        },
        {
          label: t('Today'),
          value: formatCompactQuota(stats?.today_quota),
          fullValue: formatQuota(stats?.today_quota ?? 0),
          tone: 'warning' as const,
        },
      ],
    },
    {
      title: t('Cost'),
      icon: Gauge,
      metrics: [
        {
          label: t('Today estimated cost'),
          value: formatCompactCurrencyUSD(stats?.today_cost),
          fullValue: formatCurrencyUSD(stats?.today_cost),
          primary: true,
        },
        {
          label: t('Total Cost'),
          value: formatCompactCurrencyUSD(stats?.total_cost),
          fullValue: formatCurrencyUSD(stats?.total_cost),
        },
        {
          label: t('Total Requests'),
          value: formatCompactNumber(stats?.total_requests),
          fullValue: formatNumber(stats?.total_requests),
        },
      ],
    },
    {
      title: t('Concurrency'),
      icon: HeartPulse,
      metrics: [
        {
          label: t('In Flight'),
          value: formatCompactNumber(stats?.current_concurrent),
          fullValue: formatNumber(stats?.current_concurrent),
          primary: true,
        },
        {
          label: t('Peak Today'),
          value: formatCompactNumber(stats?.today_peak_concurrent),
          fullValue: formatNumber(stats?.today_peak_concurrent),
          tone: 'warning' as const,
        },
        {
          label: t('Channels'),
          value: formatCompactNumber(stats?.enabled_channels),
          fullValue: formatNumber(stats?.enabled_channels),
          tone: 'success' as const,
        },
      ],
    },
  ]

  return (
    <div className='space-y-3 sm:space-y-4'>
      <div className='flex flex-wrap items-center justify-between gap-2 rounded-lg border px-3 py-2.5 sm:px-4'>
        <div className='flex flex-wrap items-center gap-x-4 gap-y-1.5'>
          <div className='text-muted-foreground flex items-center gap-1.5 text-xs'>
            <Clock3 className='size-3' aria-hidden='true' />
            <span>
              {t('Updated at {{time}}', {
                time: formatUpdatedAt(stats?.updated_at),
              })}
            </span>
          </div>
          <span className='text-muted-foreground text-xs'>
            {t('Refresh interval: {{seconds}}s', {
              seconds: REALTIME_STATS_REFRESH_MS / 1000,
            })}
          </span>
        </div>
        <Button
          type='button'
          variant='outline'
          size='sm'
          onClick={handleRefresh}
          disabled={statsQuery.isFetching}
          className='gap-1.5'
        >
          <RefreshCw
            className={cn('size-3.5', statsQuery.isFetching && 'animate-spin')}
            aria-hidden='true'
          />
          {t('Refresh')}
        </Button>
      </div>

      {error && (
        <div className='border-destructive/30 bg-destructive/5 text-destructive rounded-lg border px-4 py-3 text-sm'>
          {t('Failed to load realtime stats')}
        </div>
      )}

      <div className='grid gap-3 sm:grid-cols-2 xl:grid-cols-3'>
        {cards.map((card) => (
          <CompactRealtimeStatCard
            key={card.title}
            card={card}
            loading={loading}
            error={error}
          />
        ))}
      </div>

      <div className='grid gap-3 xl:grid-cols-[minmax(0,1fr)_24rem]'>
        <ModelsRankingTable
          models={stats?.top_models ?? []}
          loading={loading}
        />
        <PanelWrapper
          title={t('Resource Snapshot')}
          description={t('Quota, channel and token status at a glance.')}
          loading={loading}
          height='h-72'
        >
          <div className='divide-y'>
            <UsageRow
              label={t('Total Quota')}
              value={formatQuota(stats?.total_quota ?? 0)}
              description={t('All user quota combined')}
            />
            <UsageRow
              label={t('Total Tokens Used')}
              value={formatTokens(stats?.used_quota ?? 0)}
              description={t('Quota units consumed historically')}
            />
            <UsageRow
              label={t('Enabled Channels')}
              value={`${formatNumber(stats?.enabled_channels)} / ${formatNumber(stats?.total_channels)}`}
              description={t('Available upstream channels')}
              valueClassName={
                stats?.disabled_channels ? 'text-warning' : 'text-success'
              }
            />
            <UsageRow
              label={t('Expired Tokens')}
              value={formatNumber(stats?.expired_tokens)}
              description={t('Tokens no longer available')}
              valueClassName={stats?.expired_tokens ? 'text-warning' : ''}
            />
          </div>
        </PanelWrapper>
      </div>

      <UsersRankingTable users={stats?.top_users ?? []} loading={loading} />

    </div>
  )
}
