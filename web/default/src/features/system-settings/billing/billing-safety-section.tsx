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
import { useMemo, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import dayjs from '@/lib/dayjs'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Card,
  CardAction,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyTitle,
} from '@/components/ui/empty'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import { Spinner } from '@/components/ui/spinner'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import {
  disableBatchUpdate,
  enableBatchUpdate,
  getBillingSafetyStatus,
  repairBillingReconciliationIssue,
  scanBillingReconciliationIssues,
} from '../api'
import { SettingsSection } from '../components/settings-section'
import type { BillingReconciliationIssue } from '../types'

const ISSUE_TYPES = [
  { value: '', labelKey: 'All issue types' },
  { value: 'task_billing_incident', labelKey: 'Task billing incidents' },
  {
    value: 'task_failure_missing_refund',
    labelKey: 'Failed tasks missing refund',
  },
  {
    value: 'task_success_invalid_quota',
    labelKey: 'Successful tasks with invalid quota',
  },
] as const

const RANGE_OPTIONS = [
  { value: 24, labelKey: 'Last 24 hours' },
  { value: 72, labelKey: 'Last 3 days' },
  { value: 168, labelKey: 'Last 7 days' },
  { value: 720, labelKey: 'Last 30 days' },
] as const

const BATCH_UPDATE_STATUS_TOAST_ID = 'billing-batch-update-status'

function issueKey(issue: BillingReconciliationIssue) {
  return [
    issue.type,
    issue.task_db_id ?? 0,
    issue.task_id ?? '',
    issue.log_id ?? 0,
  ].join(':')
}

function formatTime(timestamp?: number) {
  if (!timestamp) return '--'
  return dayjs.unix(timestamp).format('YYYY-MM-DD HH:mm:ss')
}

function issueLabel(type: string) {
  return ISSUE_TYPES.find((item) => item.value === type)?.labelKey ?? type
}

export function BillingSafetySection() {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const [hours, setHours] = useState(24)
  const [limit, setLimit] = useState(200)
  const [issueType, setIssueType] = useState('')
  const [issues, setIssues] = useState<BillingReconciliationIssue[]>([])
  const [hasScanned, setHasScanned] = useState(false)
  const [disableDialogOpen, setDisableDialogOpen] = useState(false)
  const [enableDialogOpen, setEnableDialogOpen] = useState(false)
  const [repairIssue, setRepairIssue] =
    useState<BillingReconciliationIssue | null>(null)

  const statusQuery = useQuery({
    queryKey: ['billing-safety-status'],
    queryFn: getBillingSafetyStatus,
  })

  const scanMutation = useMutation({
    mutationFn: () =>
      scanBillingReconciliationIssues({
        hours,
        limit,
        issue: issueType || undefined,
      }),
    onSuccess: (res) => {
      if (!res.success) {
        toast.error(res.message || t('Billing reconciliation scan failed'))
        return
      }
      setIssues(res.data.issues)
      setHasScanned(true)
      toast.success(
        res.data.count > 0
          ? t('{{count}} billing issue(s) found.', { count: res.data.count })
          : t('No billing issues found for the selected range.')
      )
    },
    onError: (error) => {
      const message =
        error instanceof Error
          ? error.message
          : t('Billing reconciliation scan failed')
      toast.error(message)
    },
  })

  const disableMutation = useMutation({
    mutationFn: disableBatchUpdate,
    onSuccess: (res) => {
      if (!res.success) {
        toast.error(res.message || t('Failed to disable batch updates'))
        return
      }
      toast.success(t('Batch quota updates disabled.'), {
        id: BATCH_UPDATE_STATUS_TOAST_ID,
      })
      queryClient.invalidateQueries({ queryKey: ['billing-safety-status'] })
      queryClient.invalidateQueries({ queryKey: ['system-options'] })
      setDisableDialogOpen(false)
    },
    onError: (error) => {
      const message =
        error instanceof Error
          ? error.message
          : t('Failed to disable batch updates')
      toast.error(message)
    },
  })

  const enableMutation = useMutation({
    mutationFn: enableBatchUpdate,
    onSuccess: (res) => {
      if (!res.success) {
        toast.error(res.message || t('Failed to enable batch updates'))
        return
      }
      toast.success(t('Batch quota updates enabled.'), {
        id: BATCH_UPDATE_STATUS_TOAST_ID,
      })
      queryClient.invalidateQueries({ queryKey: ['billing-safety-status'] })
      queryClient.invalidateQueries({ queryKey: ['system-options'] })
      setEnableDialogOpen(false)
    },
    onError: (error) => {
      const message =
        error instanceof Error
          ? error.message
          : t('Failed to enable batch updates')
      toast.error(message)
    },
  })

  const repairMutation = useMutation({
    mutationFn: (issue: BillingReconciliationIssue) =>
      repairBillingReconciliationIssue(issue),
    onSuccess: (res, issue) => {
      if (!res.success) {
        toast.error(res.message || t('Billing repair failed'))
        return
      }
      toast.success(
        res.data.repaired
          ? t('Billing issue repaired.')
          : t('Billing issue repair skipped.')
      )
      setIssues((current) =>
        current.filter((item) => issueKey(item) !== issueKey(issue))
      )
      setRepairIssue(null)
      queryClient.invalidateQueries({ queryKey: ['billing-safety-status'] })
    },
    onError: (error) => {
      const message =
        error instanceof Error ? error.message : t('Billing repair failed')
      toast.error(message)
    },
  })

  const status = statusQuery.data?.data
  const repairableCount = useMemo(
    () => issues.filter((issue) => issue.repairable).length,
    [issues]
  )

  return (
    <SettingsSection title={t('Billing Safety & Reconciliation')}>
      <div className='grid gap-4 xl:grid-cols-[minmax(0,0.9fr)_minmax(0,1.4fr)]'>
        <Card>
          <CardHeader>
            <CardTitle>{t('Batch quota updates')}</CardTitle>
            <CardDescription>
              {t(
                'Use direct quota writes for commercial launch, then enable batch mode only after durable retry/outbox safeguards exist.'
              )}
            </CardDescription>
            <CardAction>
              <Badge
                variant={
                  status?.batch_update_enabled ? 'destructive' : 'secondary'
                }
              >
                {status?.batch_update_enabled ? t('Enabled') : t('Disabled')}
              </Badge>
            </CardAction>
          </CardHeader>
          <CardContent>
            <div className='flex flex-col gap-4'>
              {status?.batch_update_enabled ? (
                <Alert variant='destructive'>
                  <AlertTitle>{t('Commercial risk')}</AlertTitle>
                  <AlertDescription>
                    {t(
                      'Batch quota updates are currently enabled. If a flush fails, quota deltas may require manual recovery.'
                    )}
                  </AlertDescription>
                </Alert>
              ) : (
                <Alert>
                  <AlertTitle>{t('Safer accounting mode')}</AlertTitle>
                  <AlertDescription>
                    {t(
                      'Batch quota updates are disabled. Requests write quota changes directly to the database.'
                    )}
                  </AlertDescription>
                </Alert>
              )}

              <div className='grid gap-3 text-sm sm:grid-cols-2'>
                <div className='rounded-lg border p-3'>
                  <div className='text-muted-foreground'>
                    {t('Pending batch records')}
                  </div>
                  <div className='mt-1 font-medium'>
                    {status?.batch_update_pending_records ?? '--'}
                  </div>
                </div>
                <div className='rounded-lg border p-3'>
                  <div className='text-muted-foreground'>
                    {t('Flush interval')}
                  </div>
                  <div className='mt-1 font-medium'>
                    {status
                      ? t('{{seconds}} seconds', {
                          seconds: status.batch_update_interval_seconds,
                        })
                      : '--'}
                  </div>
                </div>
                <div className='rounded-lg border p-3'>
                  <div className='text-muted-foreground'>
                    {t('Environment flag')}
                  </div>
                  <div className='mt-1 font-medium'>
                    {status?.batch_update_env_enabled
                      ? 'BATCH_UPDATE_ENABLED=true'
                      : '--'}
                  </div>
                </div>
                <div className='rounded-lg border p-3'>
                  <div className='text-muted-foreground'>
                    {t('Runtime profile')}
                  </div>
                  <div className='mt-1 font-medium'>
                    {status?.production_like
                      ? t('Production-like')
                      : t('Development')}
                  </div>
                </div>
              </div>

              <div className='flex flex-wrap gap-2'>
                <Button
                  type='button'
                  variant='outline'
                  onClick={() =>
                    queryClient.invalidateQueries({
                      queryKey: ['billing-safety-status'],
                    })
                  }
                  disabled={statusQuery.isFetching}
                >
                  {statusQuery.isFetching ? (
                    <Spinner data-icon='inline-start' />
                  ) : null}
                  {t('Refresh status')}
                </Button>
                {status?.batch_update_enabled ? (
                  <Button
                    type='button'
                    variant='destructive'
                    disabled={disableMutation.isPending}
                    onClick={() => setDisableDialogOpen(true)}
                  >
                    {disableMutation.isPending ? (
                      <Spinner data-icon='inline-start' />
                    ) : null}
                    {t('Disable batch updates')}
                  </Button>
                ) : (
                  <Button
                    type='button'
                    variant='outline'
                    disabled={!status || enableMutation.isPending}
                    onClick={() => setEnableDialogOpen(true)}
                  >
                    {enableMutation.isPending ? (
                      <Spinner data-icon='inline-start' />
                    ) : null}
                    {t('Enable batch updates')}
                  </Button>
                )}
              </div>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>{t('Daily billing reconciliation')}</CardTitle>
            <CardDescription>
              {t(
                'Scan task billing anomalies and repair only issues that are safe to handle automatically.'
              )}
            </CardDescription>
            <CardAction>
              <Badge variant={issues.length > 0 ? 'destructive' : 'secondary'}>
                {hasScanned
                  ? t('{{count}} issue(s)', { count: issues.length })
                  : t('Not scanned')}
              </Badge>
            </CardAction>
          </CardHeader>
          <CardContent>
            <div className='flex flex-col gap-4'>
              <div className='grid gap-3 md:grid-cols-[160px_minmax(180px,1fr)_120px_auto]'>
                <div className='flex flex-col gap-2'>
                  <Label htmlFor='billing-reconcile-range'>
                    {t('Time range')}
                  </Label>
                  <NativeSelect
                    id='billing-reconcile-range'
                    value={hours}
                    onChange={(event) => setHours(Number(event.target.value))}
                  >
                    {RANGE_OPTIONS.map((option) => (
                      <NativeSelectOption
                        key={option.value}
                        value={option.value}
                      >
                        {t(option.labelKey)}
                      </NativeSelectOption>
                    ))}
                  </NativeSelect>
                </div>
                <div className='flex flex-col gap-2'>
                  <Label htmlFor='billing-reconcile-issue'>
                    {t('Issue type')}
                  </Label>
                  <NativeSelect
                    id='billing-reconcile-issue'
                    value={issueType}
                    onChange={(event) => setIssueType(event.target.value)}
                  >
                    {ISSUE_TYPES.map((option) => (
                      <NativeSelectOption
                        key={option.value || 'all'}
                        value={option.value}
                      >
                        {t(option.labelKey)}
                      </NativeSelectOption>
                    ))}
                  </NativeSelect>
                </div>
                <div className='flex flex-col gap-2'>
                  <Label htmlFor='billing-reconcile-limit'>{t('Limit')}</Label>
                  <Input
                    id='billing-reconcile-limit'
                    type='number'
                    min={1}
                    max={1000}
                    value={limit}
                    onChange={(event) => setLimit(Number(event.target.value))}
                  />
                </div>
                <div className='flex items-end'>
                  <Button
                    type='button'
                    onClick={() => scanMutation.mutate()}
                    disabled={scanMutation.isPending}
                  >
                    {scanMutation.isPending ? (
                      <Spinner data-icon='inline-start' />
                    ) : null}
                    {t('Scan now')}
                  </Button>
                </div>
              </div>

              {hasScanned && issues.length === 0 ? (
                <Empty>
                  <EmptyHeader>
                    <EmptyTitle>{t('No billing issues found')}</EmptyTitle>
                    <EmptyDescription>
                      {t(
                        'The selected time range has no matching reconciliation issues.'
                      )}
                    </EmptyDescription>
                  </EmptyHeader>
                </Empty>
              ) : null}

              {issues.length > 0 ? (
                <div className='flex flex-col gap-3'>
                  <div className='text-muted-foreground text-sm'>
                    {t(
                      '{{repairable}} of {{total}} issue(s) can be repaired automatically.',
                      {
                        repairable: repairableCount,
                        total: issues.length,
                      }
                    )}
                  </div>
                  <Table>
                    <TableHeader>
                      <TableRow>
                        <TableHead>{t('Severity')}</TableHead>
                        <TableHead>{t('Type')}</TableHead>
                        <TableHead>{t('Task')}</TableHead>
                        <TableHead>{t('Quota')}</TableHead>
                        <TableHead>{t('Created At')}</TableHead>
                        <TableHead>{t('Reason')}</TableHead>
                        <TableHead className='text-right'>
                          {t('Action')}
                        </TableHead>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {issues.map((issue) => (
                        <TableRow key={issueKey(issue)}>
                          <TableCell>
                            <Badge variant='outline'>{issue.severity}</Badge>
                          </TableCell>
                          <TableCell>{t(issueLabel(issue.type))}</TableCell>
                          <TableCell>
                            <div className='flex flex-col gap-1'>
                              <span>{issue.task_id || '--'}</span>
                              {issue.task_db_id ? (
                                <span className='text-muted-foreground text-xs'>
                                  #{issue.task_db_id}
                                </span>
                              ) : null}
                            </div>
                          </TableCell>
                          <TableCell>{issue.quota ?? '--'}</TableCell>
                          <TableCell>{formatTime(issue.created_at)}</TableCell>
                          <TableCell className='max-w-[360px] whitespace-normal'>
                            {issue.reason}
                          </TableCell>
                          <TableCell className='text-right'>
                            <Button
                              type='button'
                              size='sm'
                              variant={issue.repairable ? 'outline' : 'ghost'}
                              disabled={
                                !issue.repairable || repairMutation.isPending
                              }
                              onClick={() => setRepairIssue(issue)}
                            >
                              {t(issue.repairable ? 'Repair' : 'Manual review')}
                            </Button>
                          </TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                </div>
              ) : !hasScanned ? (
                <Empty>
                  <EmptyHeader>
                    <EmptyTitle>{t('Run a reconciliation scan')}</EmptyTitle>
                    <EmptyDescription>
                      {t(
                        'Use this panel daily before or after settlement windows.'
                      )}
                    </EmptyDescription>
                  </EmptyHeader>
                  <EmptyContent>
                    <Button type='button' onClick={() => scanMutation.mutate()}>
                      {t('Scan last 24 hours')}
                    </Button>
                  </EmptyContent>
                </Empty>
              ) : null}
            </div>
          </CardContent>
        </Card>
      </div>

      <AlertDialog open={disableDialogOpen} onOpenChange={setDisableDialogOpen}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>
              {t('Disable batch quota updates?')}
            </AlertDialogTitle>
            <AlertDialogDescription>
              {t(
                'This will persist BatchUpdateEnabled=false, stop new batch quota records, and flush currently pending records in this process.'
              )}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>{t('Cancel')}</AlertDialogCancel>
            <AlertDialogAction onClick={() => disableMutation.mutate()}>
              {t('Disable')}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>

      <AlertDialog open={enableDialogOpen} onOpenChange={setEnableDialogOpen}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>
              {t('Enable batch quota updates?')}
            </AlertDialogTitle>
            <AlertDialogDescription>
              {t(
                'This will persist BatchUpdateEnabled=true and start the in-process batch updater. Use it only if you accept the retry/outbox risk.'
              )}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>{t('Cancel')}</AlertDialogCancel>
            <AlertDialogAction onClick={() => enableMutation.mutate()}>
              {t('Enable')}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>

      <AlertDialog
        open={repairIssue !== null}
        onOpenChange={(open) => {
          if (!open) setRepairIssue(null)
        }}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{t('Repair billing issue?')}</AlertDialogTitle>
            <AlertDialogDescription>
              {t(
                'Only the selected issue will be repaired. The operation is idempotent and will be skipped if a refund log already exists.'
              )}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>{t('Cancel')}</AlertDialogCancel>
            <AlertDialogAction
              onClick={() => {
                if (repairIssue) repairMutation.mutate(repairIssue)
              }}
            >
              {t('Repair')}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </SettingsSection>
  )
}
