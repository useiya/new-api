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
import { useStatus } from '@/hooks/use-status'

import { SettingsPage } from '../components/settings-page'
import type { OperationsSettings } from '../types'
import {
  OPERATIONS_DEFAULT_SECTION,
  getOperationsSectionContent,
  getOperationsSectionMeta,
} from './section-registry.tsx'

const defaultOperationsSettings: OperationsSettings = {
  RetryTimes: 0,
  MaxChannelAttempts: 3,
  UserMaxConcurrentRequests: 0,
  RelayRateLimitEnabled: true,
  RelayPreAuthRateLimitNum: 120,
  RelayPreAuthRateLimitDuration: 60,
  RelayModelsRateLimitNum: 60,
  RelayModelsRateLimitDuration: 60,
  RelayTextRateLimitNum: 60,
  RelayTextRateLimitDuration: 60,
  RelayEmbeddingRateLimitNum: 60,
  RelayEmbeddingRateLimitDuration: 60,
  RelayImageRateLimitNum: 10,
  RelayImageRateLimitDuration: 60,
  RelayAudioRateLimitNum: 10,
  RelayAudioRateLimitDuration: 60,
  RelayRealtimeRateLimitNum: 5,
  RelayRealtimeRateLimitDuration: 60,
  RelayTaskRateLimitNum: 10,
  RelayTaskRateLimitDuration: 60,
  RelayGlobalConcurrentRequests: 0,
  RelayDownstreamEnabled: true,
  RelayRequestBodyLimitEnabled: true,
  RelayModelsBodyLimitMB: 1,
  RelayTextBodyLimitMB: 8,
  RelayEmbeddingBodyLimitMB: 8,
  RelayImageBodyLimitMB: 32,
  RelayAudioBodyLimitMB: 64,
  RelayRealtimeBodyLimitMB: 4,
  RelayTaskBodyLimitMB: 32,
  CompressedRequestGuardEnabled: true,
  CompressedRequestMaxRatio: 80,
  RelayActiveConnectionLimitEnabled: true,
  RelayRealtimeActiveConnLimit: 2,
  RelayStreamActiveConnLimit: 10,
  RelayAttackModeEnabled: false,
  AttackModeRateLimitPercent: 50,
  AttackModeBodyLimitPercent: 50,
  AttackModeActiveConnLimitPercent: 50,
  AttackModeCompressedMaxRatio: 20,
  AttackModeResponseBodyLimitMB: 0,
  AttackModeDisableModels: false,
  GeoFilterEnabled: false,
  GeoFilterMode: 'blacklist',
  GeoBlockedCountries: '',
  GeoAllowedCountries: '',
  GeoIPSourceURL: '',
  GeoIPAutoUpdateEnabled: false,
  GeoIPUpdateIntervalHours: 168,
  GeoIPCacheTTLSeconds: 300,
  DefaultCollapseSidebar: false,
  DemoSiteEnabled: false,
  SelfUseModeEnabled: false,
  ChannelDisableThreshold: '',
  QuotaRemindThreshold: '',
  AutomaticDisableChannelEnabled: false,
  AutomaticEnableChannelEnabled: false,
  AutomaticDisableKeywords: '',
  AutomaticDisableStatusCodes: '401',
  AutomaticRetryStatusCodes:
    '100-199,300-399,401-407,409-499,500-503,505-523,525-599',
  'monitor_setting.auto_test_channel_enabled': false,
  'monitor_setting.auto_test_channel_minutes': 10,
  SMTPServer: '',
  SMTPPort: '',
  SMTPAccount: '',
  SMTPFrom: '',
  SMTPToken: '',
  SMTPSSLEnabled: false,
  SMTPStartTLSEnabled: false,
  SMTPInsecureSkipVerify: false,
  SMTPForceAuthLogin: false,
  WorkerUrl: '',
  WorkerValidKey: '',
  WorkerAllowHttpImageRequestEnabled: false,
  LogConsumeEnabled: false,
  'performance_setting.disk_cache_enabled': false,
  'performance_setting.disk_cache_threshold_mb': 10,
  'performance_setting.disk_cache_max_size_mb': 1024,
  'performance_setting.disk_cache_path': '',
  'performance_setting.monitor_enabled': false,
  'performance_setting.monitor_cpu_threshold': 90,
  'performance_setting.monitor_memory_threshold': 90,
  'performance_setting.monitor_disk_threshold': 95,
  'perf_metrics_setting.enabled': true,
  'perf_metrics_setting.flush_interval': 5,
  'perf_metrics_setting.bucket_time': 'hour',
  'perf_metrics_setting.retention_days': 0,
}

export function OperationsSettings() {
  const { status } = useStatus()

  return (
    <SettingsPage
      routePath='/_authenticated/system-settings/operations/$section'
      defaultSettings={defaultOperationsSettings}
      defaultSection={OPERATIONS_DEFAULT_SECTION}
      getSectionContent={getOperationsSectionContent}
      getSectionMeta={getOperationsSectionMeta}
      extraArgs={[
        status?.version as string | undefined,
        status?.start_time as number | null | undefined,
      ]}
      loadingMessage='Loading maintenance settings...'
    />
  )
}
