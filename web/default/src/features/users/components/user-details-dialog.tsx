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
import { useEffect, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Loader2 } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { formatCompactNumber, formatQuota } from '@/lib/format'
import { cn } from '@/lib/utils'
import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { Dialog } from '@/components/dialog'
import { getLogStats } from '@/features/usage-logs/api'
import { getUser } from '../api'
import type { User } from '../types'

const CONSUMPTION_RANGES = [
  { value: '24h', labelKey: '24 Hours' },
  { value: 'today', labelKey: 'Today' },
  { value: '7d', labelKey: '7 Days' },
  { value: '14d', labelKey: '14 Days' },
  { value: '30d', labelKey: '30 Days' },
] as const

type ConsumptionRange = (typeof CONSUMPTION_RANGES)[number]['value']

interface UserDetailsDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  user?: User | null
}

function InfoItem({ label, value }: { label: string; value: string | number }) {
  return (
    <div className='flex flex-col gap-1.5'>
      <Label className='text-muted-foreground text-xs'>{label}</Label>
      <div className='text-sm font-semibold break-words'>{value}</div>
    </div>
  )
}

function getConsumptionTimestamps(range: ConsumptionRange) {
  const now = new Date()
  const end = Math.floor(now.getTime() / 1000)

  if (range === 'today') {
    const start = new Date(now)
    start.setHours(0, 0, 0, 0)
    return {
      start_timestamp: Math.floor(start.getTime() / 1000),
      end_timestamp: end,
    }
  }

  const daysByRange: Record<
    Exclude<ConsumptionRange, 'today' | '24h'>,
    number
  > = {
    '7d': 7,
    '14d': 14,
    '30d': 30,
  }

  const seconds = range === '24h' ? 24 * 3600 : daysByRange[range] * 24 * 3600
  return { start_timestamp: end - seconds, end_timestamp: end }
}

function ConsumptionStats({ user }: { user: User }) {
  const { t } = useTranslation()
  const [range, setRange] = useState<ConsumptionRange>('24h')

  const { data, isLoading, isFetching, error } = useQuery({
    queryKey: ['user-consumption-stats', user.username, range],
    queryFn: async () => {
      const result = await getLogStats({
        ...getConsumptionTimestamps(range),
        type: 2,
        username: user.username,
      })
      if (!result.success) {
        throw new Error(
          result.message || 'Failed to load consumption statistics'
        )
      }
      return result.data
    },
    enabled: !!user.username,
  })

  useEffect(() => {
    if (error) {
      toast.error(
        error instanceof Error
          ? error.message
          : t('Failed to load consumption statistics')
      )
    }
  }, [error, t])

  return (
    <div className='flex flex-col gap-4'>
      <div className='bg-muted/60 flex w-fit max-w-full flex-wrap items-center gap-1 rounded-lg p-1'>
        {CONSUMPTION_RANGES.map((option) => (
          <Button
            key={option.value}
            type='button'
            size='sm'
            variant='ghost'
            onClick={() => setRange(option.value)}
            className={cn(
              'text-muted-foreground h-8 px-3 text-sm font-medium',
              range === option.value &&
                'bg-background text-foreground hover:bg-background hover:text-foreground shadow-sm'
            )}
          >
            {t(option.labelKey)}
          </Button>
        ))}
      </div>

      {isLoading || isFetching ? (
        <div className='flex items-center justify-center py-8'>
          <Loader2 className='text-muted-foreground size-6 animate-spin' />
        </div>
      ) : (
        <div className='grid grid-cols-2 gap-3 sm:grid-cols-4'>
          <div className='rounded-lg border p-3'>
            <div className='text-muted-foreground text-xs font-medium'>
              {t('Usage')}
            </div>
            <div className='mt-2 text-xl font-bold'>
              {formatQuota(data?.quota ?? 0)}
            </div>
          </div>
          <div className='rounded-lg border p-3'>
            <div className='text-muted-foreground text-xs font-medium'>
              {t('Token')}
            </div>
            <div className='mt-2 text-xl font-bold'>
              {formatCompactNumber(data?.token ?? 0)}
            </div>
          </div>
          <div className='rounded-lg border p-3'>
            <div className='text-muted-foreground text-xs font-medium'>
              {t('RPM')}
            </div>
            <div className='mt-2 text-xl font-bold'>{data?.rpm ?? 0}</div>
          </div>
          <div className='rounded-lg border p-3'>
            <div className='text-muted-foreground text-xs font-medium'>
              {t('TPM')}
            </div>
            <div className='mt-2 text-xl font-bold'>{data?.tpm ?? 0}</div>
          </div>
        </div>
      )}
    </div>
  )
}

export function UserDetailsDialog({
  open,
  onOpenChange,
  user,
}: UserDetailsDialogProps) {
  const { t } = useTranslation()
  const userId = user?.id

  const { data: userInfo, isLoading } = useQuery({
    queryKey: ['user-details', userId],
    queryFn: async () => {
      if (!userId) return null
      const result = await getUser(userId)
      if (!result.success) {
        throw new Error(result.message || 'Failed to fetch user information')
      }
      return result.data ?? null
    },
    enabled: open && !!userId,
  })

  const detail = userInfo ?? user

  return (
    <Dialog
      open={open}
      onOpenChange={onOpenChange}
      title={t('User Details')}
      description={t(
        'View detailed information about this user including balance, usage statistics, and invitation details.'
      )}
      contentClassName='sm:max-w-2xl'
      contentHeight='auto'
      bodyClassName='flex flex-col gap-4'
    >
      {isLoading && !detail ? (
        <div className='flex items-center justify-center py-8'>
          <Loader2 className='text-muted-foreground size-6 animate-spin' />
        </div>
      ) : detail ? (
        <Tabs defaultValue='basic' className='gap-4'>
          <TabsList>
            <TabsTrigger value='basic'>{t('Basic Information')}</TabsTrigger>
            <TabsTrigger value='consumption'>
              {t('Consumption Statistics')}
            </TabsTrigger>
          </TabsList>
          <TabsContent value='basic'>
            <div className='grid grid-cols-2 gap-4 py-2'>
              <InfoItem label={t('User ID')} value={detail.id} />
              <InfoItem label={t('Username')} value={detail.username} />
              <InfoItem
                label={t('Display Name')}
                value={detail.display_name || '-'}
              />
              <InfoItem
                label={t('Balance')}
                value={formatQuota(detail.quota)}
              />
              <InfoItem
                label={t('Used Quota')}
                value={formatQuota(detail.used_quota)}
              />
              <InfoItem
                label={t('Request Count')}
                value={formatCompactNumber(detail.request_count)}
              />
              <InfoItem label={t('User Group')} value={detail.group || '-'} />
              <InfoItem
                label={t('Invitation Code')}
                value={detail.aff_code || '-'}
              />
              <InfoItem
                label={t('Invited Users')}
                value={formatCompactNumber(detail.aff_count ?? 0)}
              />
              {detail.remark ? (
                <InfoItem label={t('Remark')} value={detail.remark} />
              ) : null}
            </div>
          </TabsContent>
          <TabsContent value='consumption'>
            <ConsumptionStats user={detail} />
          </TabsContent>
        </Tabs>
      ) : (
        <div className='text-muted-foreground py-8 text-center text-sm'>
          {t('No user information available')}
        </div>
      )}
    </Dialog>
  )
}
