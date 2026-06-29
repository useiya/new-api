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
  Server,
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
  DashboardSystemStatus,
  DashboardUserUsageStats,
} from '@/features/dashboard/types'
import { getCommonHeaders } from '@/lib/api'
import {
  formatCurrencyUSD,
  formatNumber,
  formatQuota,
  formatTokens,
} from '@/lib/format'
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
import { Badge } from '@/components/ui/badge'
import { PanelWrapper } from '../ui/panel-wrapper'
import { StatCard, type StatCardDetail } from '../ui/stat-card'

const REALTIME_STATS_REFRESH_MS = 5000
const REALTIME_STATS_STREAM_INTERVAL_SECONDS = 5

type RealtimeStatCardConfig = {
  title: string
  value: string
  description: string
  icon: LucideIcon
  tone: 'rose' | 'teal' | 'gray'
  details: StatCardDetail[]
}

function successRate(stats?: DashboardStats | null) {
  if (!stats || stats.today_requests <= 0) return null
  return (stats.success_requests / stats.today_requests) * 100
}

function formatPercentValue(value: number | null | undefined) {
  if (value == null || !Number.isFinite(value)) return '-'
  return `${value.toFixed(2)}%`
}

function formatUpdatedAt(value?: string) {
  if (!value) return '-'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return date.toLocaleString()
}

function statusVariant(value?: string) {
  return value === 'online' ? 'default' : 'destructive'
}

function statusTone(value?: string) {
  return value === 'online' ? 'text-success' : 'text-destructive'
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

function UsageRow(props: {
  label: string
  value: string
  description: string
  valueClassName?: string
}) {
  return (
    <div className='flex items-start justify-between gap-3 border-b py-3 last:border-b-0'>
      <div className='min-w-0'>
        <div className='text-sm font-medium'>{props.label}</div>
        <div className='text-muted-foreground mt-0.5 text-xs'>
          {props.description}
        </div>
      </div>
      <div
        className={cn(
          'font-mono text-sm font-semibold tabular-nums',
          props.valueClassName
        )}
      >
        {props.value}
      </div>
    </div>
  )
}

function SystemStatusGrid(props: {
  status?: DashboardSystemStatus
  loading: boolean
}) {
  const { t } = useTranslation()
  const status = props.status

  const items = [
    {
      label: t('CPU Usage'),
      value: formatPercentValue(status?.cpu_usage),
      badge: null,
    },
    {
      label: t('Memory Usage'),
      value: formatPercentValue(status?.memory_usage),
      badge: null,
    },
    {
      label: t('Redis Status'),
      value: status?.redis_status ?? '-',
      badge: status?.redis_status,
    },
    {
      label: t('Database Status'),
      value: status?.db_status ?? '-',
      badge: status?.db_status,
    },
  ]

  return (
    <PanelWrapper
      title={t('System Status')}
      description={t('Runtime health from the dashboard stats endpoint.')}
      loading={props.loading}
      height='h-40'
    >
      <div className='grid gap-2 sm:grid-cols-2'>
        {items.map((item) => (
          <div
            key={item.label}
            className='bg-muted/30 flex items-center justify-between gap-3 rounded-lg border px-3 py-2.5'
          >
            <span className='text-muted-foreground text-xs font-medium'>
              {item.label}
            </span>
            {item.badge ? (
              <Badge
                variant={statusVariant(item.badge)}
                className='font-mono capitalize'
              >
                {item.value}
              </Badge>
            ) : (
              <span className='font-mono text-sm font-semibold tabular-nums'>
                {item.value}
              </span>
            )}
          </div>
        ))}
      </div>
    </PanelWrapper>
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
                <div className='min-w-0'>
                  <div className='truncate font-medium'>{user.username}</div>
                  <div className='text-muted-foreground font-mono text-xs'>
                    #{user.user_id}
                  </div>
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
    refetch().then((result) => {
      if (result.data?.data) {
        setStreamStats(result.data.data)
      }
    })
  }, [refetch])

  const stats = streamStats ?? statsQuery.data?.data
  const loading = !stats && statsQuery.isLoading
  const error = !stats && (statsQuery.isError || streamError)
  const rate = successRate(stats)

  const cards: RealtimeStatCardConfig[] = [
    {
      title: t('Users'),
      value: formatNumber(stats?.total_users),
      description: t('{{count}} new today', {
        count: formatNumber(stats?.today_new_users),
      }),
      icon: Users,
      tone: 'teal' as const,
      details: [
        {
          label: t('Active Today'),
          value: formatNumber(stats?.active_users),
          tone: 'success' as const,
        },
        {
          label: t('Disabled'),
          value: formatNumber(stats?.disabled_users),
          tone: 'muted' as const,
        },
      ],
    },
    {
      title: t('Tokens'),
      value: formatNumber(stats?.total_tokens),
      description: t('Enabled token inventory'),
      icon: KeyRound,
      tone: 'gray' as const,
      details: [
        {
          label: t('Active'),
          value: formatNumber(stats?.active_tokens),
          tone: 'success' as const,
        },
        {
          label: t('Exhausted'),
          value: formatNumber(stats?.exhausted_tokens),
          tone: 'warning' as const,
        },
      ],
    },
    {
      title: t('Requests'),
      value: formatNumber(stats?.today_requests),
      description: t('{{count}} in current hour', {
        count: formatNumber(stats?.hourly_requests),
      }),
      icon: Activity,
      tone: 'teal' as const,
      details: [
        {
          label: t('Success Rate'),
          value: formatPercentValue(rate),
          tone: rate != null && rate >= 95 ? 'success' : 'warning',
        },
        {
          label: t('Failed Today'),
          value: formatNumber(stats?.failed_requests),
          tone: stats?.failed_requests ? 'destructive' : 'muted',
        },
      ],
    },
    {
      title: t('Quota'),
      value: formatQuota(stats?.remaining_quota ?? 0),
      description: t('Remaining quota'),
      icon: WalletCards,
      tone: 'gray' as const,
      details: [
        {
          label: t('Used'),
          value: formatQuota(stats?.used_quota ?? 0),
        },
        {
          label: t('Today'),
          value: formatQuota(stats?.today_quota ?? 0),
          tone: 'warning' as const,
        },
      ],
    },
    {
      title: t('Cost'),
      value: formatCurrencyUSD(stats?.today_cost),
      description: t('Today estimated cost'),
      icon: Gauge,
      tone: 'rose' as const,
      details: [
        {
          label: t('Total Cost'),
          value: formatCurrencyUSD(stats?.total_cost),
        },
        {
          label: t('Total Requests'),
          value: formatNumber(stats?.total_requests),
        },
      ],
    },
    {
      title: t('Concurrency'),
      value: formatNumber(stats?.current_concurrent),
      description: t('Current in-flight requests'),
      icon: HeartPulse,
      tone: 'teal' as const,
      details: [
        {
          label: t('Peak Today'),
          value: formatNumber(stats?.today_peak_concurrent),
          tone: 'warning' as const,
        },
        {
          label: t('Channels'),
          value: formatNumber(stats?.enabled_channels),
          tone: 'success' as const,
        },
      ],
    },
  ]

  return (
    <div className='space-y-3 sm:space-y-4'>
      <div className='flex flex-wrap items-center justify-between gap-2 rounded-lg border px-3 py-2.5 sm:px-4'>
        <div className='flex flex-wrap items-center gap-x-4 gap-y-1.5'>
          <div className='flex items-center gap-1.5'>
            <Server
              className='text-muted-foreground/60 size-3.5'
              aria-hidden='true'
            />
            <span className='text-sm font-semibold'>{t('Realtime Stats')}</span>
          </div>
          <div className='text-muted-foreground flex items-center gap-1.5 text-xs'>
            <Clock3 className='size-3' aria-hidden='true' />
            <span>
              {t('Updated at {{time}}', {
                time: formatUpdatedAt(stats?.updated_at),
              })}
            </span>
          </div>
          <Badge variant={stats?.cache_hit ? 'secondary' : 'outline'}>
            {stats?.cache_hit ? t('Cache Hit') : t('Live Data')}
          </Badge>
          {streamError && <Badge variant='outline'>{t('Polling Fallback')}</Badge>}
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
          <div
            key={card.title}
            className='console-panel p-4 sm:p-5'
          >
            <StatCard
              {...card}
              loading={loading}
              error={error}
              sparkline={[
                stats?.today_requests ?? 0,
                stats?.hourly_requests ?? 0,
                stats?.success_requests ?? 0,
                stats?.failed_requests ?? 0,
                stats?.current_concurrent ?? 0,
              ]}
            />
          </div>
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

      <div className='grid gap-3 xl:grid-cols-[minmax(0,1fr)_24rem]'>
        <UsersRankingTable users={stats?.top_users ?? []} loading={loading} />
        <SystemStatusGrid status={stats?.system_status} loading={loading} />
      </div>

      <div className='text-muted-foreground flex flex-wrap items-center gap-x-4 gap-y-1 text-xs'>
        <span>
          {t('Refresh interval: {{seconds}}s', {
            seconds: REALTIME_STATS_REFRESH_MS / 1000,
          })}
        </span>
        <span
          className={cn(
            statusTone(stats?.system_status?.db_status),
            'font-medium'
          )}
        >
          {t('DB: {{status}}', {
            status: stats?.system_status?.db_status ?? '-',
          })}
        </span>
        <span
          className={cn(
            statusTone(stats?.system_status?.redis_status),
            'font-medium'
          )}
        >
          {t('Redis: {{status}}', {
            status: stats?.system_status?.redis_status ?? '-',
          })}
        </span>
      </div>
    </div>
  )
}
