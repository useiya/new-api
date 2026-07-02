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
import { api } from '@/lib/api'

import type {
  BillingBatchUpdateDisableResponse,
  BillingBatchUpdateEnableResponse,
  BillingReconciliationIssue,
  BillingReconciliationRepairResponse,
  BillingReconciliationScanResponse,
  BillingSafetyStatusResponse,
  ConfirmPaymentComplianceResponse,
  FetchUpstreamRatiosRequest,
  GeoIPUpdateTask,
  LogCleanupTask,
  SystemOptionsResponse,
  SystemTaskListResponse,
  SystemTaskResponse,
  UpdateOptionRequest,
  UpdateOptionResponse,
  UpstreamChannelsResponse,
  UpstreamRatiosResponse,
} from './types'

export async function getSystemOptions() {
  const res = await api.get<SystemOptionsResponse>('/api/option/')
  return res.data
}

export async function updateSystemOption(request: UpdateOptionRequest) {
  const res = await api.put<UpdateOptionResponse>('/api/option/', request)
  return res.data
}

export async function confirmPaymentCompliance() {
  const res = await api.post<ConfirmPaymentComplianceResponse>(
    '/api/option/payment_compliance',
    { confirmed: true }
  )
  return res.data
}

export async function startLogCleanupTask(targetTimestamp: number) {
  const res = await api.post<SystemTaskResponse<LogCleanupTask>>(
    '/api/system-task/log-cleanup',
    null,
    {
      params: { target_timestamp: targetTimestamp },
    }
  )
  return res.data
}

export async function getCurrentLogCleanupTask() {
  const res = await api.get<SystemTaskResponse<LogCleanupTask | null>>(
    '/api/system-task/current',
    {
      params: { type: 'log_cleanup' },
    }
  )
  return res.data
}

export async function startGeoIPUpdateTask() {
  const res =
    await api.post<SystemTaskResponse<GeoIPUpdateTask>>('/api/geo/update')
  return res.data
}

export async function getCurrentGeoIPUpdateTask() {
  const res = await api.get<SystemTaskResponse<GeoIPUpdateTask | null>>(
    '/api/geo/update/current'
  )
  return res.data
}

export async function getSystemTask(taskId: string) {
  const res = await api.get<SystemTaskResponse<LogCleanupTask>>(
    `/api/system-task/${taskId}`
  )
  return res.data
}

export async function listSystemTasks(limit = 20) {
  const res = await api.get<SystemTaskListResponse>('/api/system-task/list', {
    params: { limit },
  })
  return res.data
}

export async function getBillingSafetyStatus() {
  const res = await api.get<BillingSafetyStatusResponse>(
    '/api/billing-safety/status'
  )
  return res.data
}

export async function disableBatchUpdate() {
  const res = await api.post<BillingBatchUpdateDisableResponse>(
    '/api/billing-safety/batch-update/disable'
  )
  return res.data
}

export async function enableBatchUpdate() {
  const res = await api.post<BillingBatchUpdateEnableResponse>(
    '/api/billing-safety/batch-update/enable'
  )
  return res.data
}

export async function scanBillingReconciliationIssues(params: {
  hours?: number
  since?: number
  limit?: number
  issue?: string
}) {
  const res = await api.get<BillingReconciliationScanResponse>(
    '/api/billing-safety/reconciliation/issues',
    { params }
  )
  return res.data
}

export async function repairBillingReconciliationIssue(
  issue: BillingReconciliationIssue,
  dryRun = false
) {
  const res = await api.post<BillingReconciliationRepairResponse>(
    '/api/billing-safety/reconciliation/repair',
    {
      issue,
      dry_run: dryRun,
    }
  )
  return res.data
}

export async function resetModelRatios() {
  const res = await api.post<UpdateOptionResponse>(
    '/api/option/rest_model_ratio'
  )
  return res.data
}

export async function getUpstreamChannels() {
  const res = await api.get<UpstreamChannelsResponse>(
    '/api/ratio_sync/channels'
  )
  return res.data
}

export async function fetchUpstreamRatios(request: FetchUpstreamRatiosRequest) {
  const res = await api.post<UpstreamRatiosResponse>(
    '/api/ratio_sync/fetch',
    request
  )
  return res.data
}
