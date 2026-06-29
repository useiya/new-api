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
import * as z from 'zod'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { useTranslation } from 'react-i18next'
import {
  Form,
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { Switch } from '@/components/ui/switch'
import {
  SettingsForm,
  SettingsSwitchContent,
  SettingsSwitchItem,
} from '../components/settings-form-layout'
import { SettingsPageFormActions } from '../components/settings-page-context'
import { SettingsSection } from '../components/settings-section'
import { useResetForm } from '../hooks/use-reset-form'
import { useUpdateOption } from '../hooks/use-update-option'
import { safeNumberFieldProps } from '../utils/numeric-field'

const relaySecuritySchema = z.object({
  RelayRateLimitEnabled: z.boolean(),
  RelayPreAuthRateLimitNum: z.coerce.number().min(0).max(1000000),
  RelayPreAuthRateLimitDuration: z.coerce.number().min(1).max(86400),
  RelayModelsRateLimitNum: z.coerce.number().min(0).max(1000000),
  RelayModelsRateLimitDuration: z.coerce.number().min(1).max(86400),
  RelayTextRateLimitNum: z.coerce.number().min(0).max(1000000),
  RelayTextRateLimitDuration: z.coerce.number().min(1).max(86400),
  RelayEmbeddingRateLimitNum: z.coerce.number().min(0).max(1000000),
  RelayEmbeddingRateLimitDuration: z.coerce.number().min(1).max(86400),
  RelayImageRateLimitNum: z.coerce.number().min(0).max(1000000),
  RelayImageRateLimitDuration: z.coerce.number().min(1).max(86400),
  RelayAudioRateLimitNum: z.coerce.number().min(0).max(1000000),
  RelayAudioRateLimitDuration: z.coerce.number().min(1).max(86400),
  RelayRealtimeRateLimitNum: z.coerce.number().min(0).max(1000000),
  RelayRealtimeRateLimitDuration: z.coerce.number().min(1).max(86400),
  RelayTaskRateLimitNum: z.coerce.number().min(0).max(1000000),
  RelayTaskRateLimitDuration: z.coerce.number().min(1).max(86400),
  RelayRequestBodyLimitEnabled: z.boolean(),
  RelayModelsBodyLimitMB: z.coerce.number().min(0).max(1024),
  RelayTextBodyLimitMB: z.coerce.number().min(0).max(1024),
  RelayEmbeddingBodyLimitMB: z.coerce.number().min(0).max(1024),
  RelayImageBodyLimitMB: z.coerce.number().min(0).max(1024),
  RelayAudioBodyLimitMB: z.coerce.number().min(0).max(1024),
  RelayRealtimeBodyLimitMB: z.coerce.number().min(0).max(1024),
  RelayTaskBodyLimitMB: z.coerce.number().min(0).max(1024),
  CompressedRequestGuardEnabled: z.boolean(),
  CompressedRequestMaxRatio: z.coerce.number().min(1).max(10000),
  RelayActiveConnectionLimitEnabled: z.boolean(),
  RelayRealtimeActiveConnLimit: z.coerce.number().min(0).max(1000000),
  RelayStreamActiveConnLimit: z.coerce.number().min(0).max(1000000),
  RelayAttackModeEnabled: z.boolean(),
  AttackModeRateLimitPercent: z.coerce.number().min(1).max(100),
  AttackModeBodyLimitPercent: z.coerce.number().min(1).max(100),
  AttackModeActiveConnLimitPercent: z.coerce.number().min(1).max(100),
  AttackModeCompressedMaxRatio: z.coerce.number().min(1).max(10000),
  AttackModeResponseBodyLimitMB: z.coerce.number().min(0).max(1024),
  AttackModeDisableModels: z.boolean(),
})

type RelaySecurityFormValues = z.infer<typeof relaySecuritySchema>

type RelaySecuritySectionProps = {
  defaultValues: RelaySecurityFormValues
}

const relayLimitRows: Array<{
  title: string
  description: string
  numKey: keyof RelaySecurityFormValues
  durationKey: keyof RelaySecurityFormValues
}> = [
  {
    title: 'Global relay pre-auth limit',
    description:
      'Applies before token authentication to protect relay entrypoints from unauthenticated floods.',
    numKey: 'RelayPreAuthRateLimitNum',
    durationKey: 'RelayPreAuthRateLimitDuration',
  },
  {
    title: 'Relay models limit',
    description:
      'Rate limit for model listing and model metadata relay endpoints.',
    numKey: 'RelayModelsRateLimitNum',
    durationKey: 'RelayModelsRateLimitDuration',
  },
  {
    title: 'Relay text limit',
    description:
      'Rate limit for chat, completions, responses, messages, rerank, and moderation relay endpoints.',
    numKey: 'RelayTextRateLimitNum',
    durationKey: 'RelayTextRateLimitDuration',
  },
  {
    title: 'Relay embedding limit',
    description: 'Rate limit for embedding relay endpoints.',
    numKey: 'RelayEmbeddingRateLimitNum',
    durationKey: 'RelayEmbeddingRateLimitDuration',
  },
  {
    title: 'Relay image limit',
    description:
      'Rate limit for image generation and image editing relay endpoints.',
    numKey: 'RelayImageRateLimitNum',
    durationKey: 'RelayImageRateLimitDuration',
  },
  {
    title: 'Relay audio limit',
    description:
      'Rate limit for audio transcription, translation, and speech relay endpoints.',
    numKey: 'RelayAudioRateLimitNum',
    durationKey: 'RelayAudioRateLimitDuration',
  },
  {
    title: 'Relay realtime limit',
    description: 'Rate limit for realtime relay connection attempts.',
    numKey: 'RelayRealtimeRateLimitNum',
    durationKey: 'RelayRealtimeRateLimitDuration',
  },
  {
    title: 'Relay task limit',
    description:
      'Rate limit for task-style relay endpoints such as Midjourney and Suno.',
    numKey: 'RelayTaskRateLimitNum',
    durationKey: 'RelayTaskRateLimitDuration',
  },
]

const relayBodyRows: Array<{
  title: string
  description: string
  key: keyof RelaySecurityFormValues
}> = [
  {
    title: 'Relay models body limit',
    description:
      'Maximum decompressed request body size for model metadata endpoints. Use 0 to disable this class cap.',
    key: 'RelayModelsBodyLimitMB',
  },
  {
    title: 'Relay text body limit',
    description:
      'Maximum decompressed request body size for chat, completions, responses, messages, rerank, and moderation.',
    key: 'RelayTextBodyLimitMB',
  },
  {
    title: 'Relay embedding body limit',
    description:
      'Maximum decompressed request body size for embedding endpoints.',
    key: 'RelayEmbeddingBodyLimitMB',
  },
  {
    title: 'Relay image body limit',
    description:
      'Maximum decompressed request body size for image generation and editing.',
    key: 'RelayImageBodyLimitMB',
  },
  {
    title: 'Relay audio body limit',
    description:
      'Maximum decompressed request body size for audio transcription, translation, and speech.',
    key: 'RelayAudioBodyLimitMB',
  },
  {
    title: 'Relay realtime body limit',
    description:
      'Maximum decompressed request body size for realtime connection setup requests.',
    key: 'RelayRealtimeBodyLimitMB',
  },
  {
    title: 'Relay task body limit',
    description:
      'Maximum decompressed request body size for task-style endpoints such as Midjourney and Suno.',
    key: 'RelayTaskBodyLimitMB',
  },
]

export function RelaySecuritySection({
  defaultValues,
}: RelaySecuritySectionProps) {
  const { t } = useTranslation()
  const updateOption = useUpdateOption()

  const form = useForm({
    resolver: zodResolver(relaySecuritySchema),
    defaultValues,
  })

  useResetForm(form, defaultValues)

  const onSubmit = async (data: RelaySecurityFormValues) => {
    const updates = Object.entries(data).filter(
      ([key, value]) =>
        value !== defaultValues[key as keyof RelaySecurityFormValues]
    )

    for (const [key, value] of updates) {
      await updateOption.mutateAsync({ key, value })
    }
  }

  return (
    <SettingsSection title={t('Relay Security')}>
      <Form {...form}>
        <SettingsForm onSubmit={form.handleSubmit(onSubmit)}>
          <SettingsPageFormActions
            onSave={form.handleSubmit(onSubmit)}
            isSaving={updateOption.isPending}
          />

          <FormField
            control={form.control}
            name='RelayRateLimitEnabled'
            render={({ field }) => (
              <SettingsSwitchItem>
                <SettingsSwitchContent>
                  <FormLabel>{t('Enable relay rate limiting')}</FormLabel>
                  <FormDescription>
                    {t(
                      'Apply IP-based relay rate limits before token authentication.'
                    )}
                  </FormDescription>
                </SettingsSwitchContent>
                <FormControl>
                  <Switch
                    checked={field.value}
                    onCheckedChange={field.onChange}
                  />
                </FormControl>
              </SettingsSwitchItem>
            )}
          />

          <div className='grid gap-4'>
            <div className='space-y-1'>
              <h3 className='text-sm font-semibold'>
                {t('Relay rate limits')}
              </h3>
              <p className='text-muted-foreground text-xs'>
                {t(
                  'IP-based limits that run before token authentication. Use 0 requests to disable a specific bucket.'
                )}
              </p>
            </div>
            {relayLimitRows.map((row) => (
              <div
                key={row.title}
                className='border-border/60 grid gap-4 rounded-lg border p-4 md:grid-cols-[1fr_160px_160px]'
              >
                <div className='space-y-1'>
                  <div className='text-sm font-medium'>{t(row.title)}</div>
                  <p className='text-muted-foreground text-xs'>
                    {t(row.description)}
                  </p>
                </div>

                <FormField
                  control={form.control}
                  name={row.numKey}
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>{t('Requests')}</FormLabel>
                      <FormControl>
                        <Input
                          type='number'
                          min='0'
                          max='1000000'
                          {...safeNumberFieldProps(field)}
                        />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />

                <FormField
                  control={form.control}
                  name={row.durationKey}
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>{t('Window seconds')}</FormLabel>
                      <FormControl>
                        <Input
                          type='number'
                          min='1'
                          max='86400'
                          {...safeNumberFieldProps(field)}
                        />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              </div>
            ))}
          </div>

          <FormField
            control={form.control}
            name='RelayRequestBodyLimitEnabled'
            render={({ field }) => (
              <SettingsSwitchItem>
                <SettingsSwitchContent>
                  <FormLabel>{t('Enable relay request body limits')}</FormLabel>
                  <FormDescription>
                    {t(
                      'Apply route-class body size limits after decompression to reduce memory and parser pressure.'
                    )}
                  </FormDescription>
                </SettingsSwitchContent>
                <FormControl>
                  <Switch
                    checked={field.value}
                    onCheckedChange={field.onChange}
                  />
                </FormControl>
              </SettingsSwitchItem>
            )}
          />

          <div className='grid gap-4'>
            <div className='space-y-1'>
              <h3 className='text-sm font-semibold'>
                {t('Relay body limits')}
              </h3>
              <p className='text-muted-foreground text-xs'>
                {t(
                  'Maximum decompressed request body size per relay class in MB. Use 0 to disable a specific class cap.'
                )}
              </p>
            </div>
            {relayBodyRows.map((row) => (
              <div
                key={row.title}
                className='border-border/60 grid gap-4 rounded-lg border p-4 md:grid-cols-[1fr_160px]'
              >
                <div className='space-y-1'>
                  <div className='text-sm font-medium'>{t(row.title)}</div>
                  <p className='text-muted-foreground text-xs'>
                    {t(row.description)}
                  </p>
                </div>
                <FormField
                  control={form.control}
                  name={row.key}
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>{t('MB')}</FormLabel>
                      <FormControl>
                        <Input
                          type='number'
                          min='0'
                          max='1024'
                          {...safeNumberFieldProps(field)}
                        />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              </div>
            ))}
          </div>

          <FormField
            control={form.control}
            name='CompressedRequestGuardEnabled'
            render={({ field }) => (
              <SettingsSwitchItem>
                <SettingsSwitchContent>
                  <FormLabel>{t('Enable compressed request guard')}</FormLabel>
                  <FormDescription>
                    {t(
                      'Reject gzip or Brotli requests whose decompressed size grows beyond the configured expansion ratio.'
                    )}
                  </FormDescription>
                </SettingsSwitchContent>
                <FormControl>
                  <Switch
                    checked={field.value}
                    onCheckedChange={field.onChange}
                  />
                </FormControl>
              </SettingsSwitchItem>
            )}
          />

          <div className='grid gap-4 md:grid-cols-3'>
            <FormField
              control={form.control}
              name='CompressedRequestMaxRatio'
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{t('Compressed max ratio')}</FormLabel>
                  <FormDescription>
                    {t('Maximum allowed decompressed-to-compressed ratio.')}
                  </FormDescription>
                  <FormControl>
                    <Input
                      type='number'
                      min='1'
                      max='10000'
                      {...safeNumberFieldProps(field)}
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
          </div>

          <FormField
            control={form.control}
            name='RelayActiveConnectionLimitEnabled'
            render={({ field }) => (
              <SettingsSwitchItem>
                <SettingsSwitchContent>
                  <FormLabel>
                    {t('Enable relay active connection limits')}
                  </FormLabel>
                  <FormDescription>
                    {t(
                      'Limit active realtime and streaming relay connections per authenticated user.'
                    )}
                  </FormDescription>
                </SettingsSwitchContent>
                <FormControl>
                  <Switch
                    checked={field.value}
                    onCheckedChange={field.onChange}
                  />
                </FormControl>
              </SettingsSwitchItem>
            )}
          />

          <div className='grid gap-4 md:grid-cols-2'>
            <FormField
              control={form.control}
              name='RelayRealtimeActiveConnLimit'
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{t('Realtime active connections')}</FormLabel>
                  <FormDescription>
                    {t(
                      'Maximum active realtime connections per user. Use 0 to disable.'
                    )}
                  </FormDescription>
                  <FormControl>
                    <Input
                      type='number'
                      min='0'
                      max='1000000'
                      {...safeNumberFieldProps(field)}
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
            <FormField
              control={form.control}
              name='RelayStreamActiveConnLimit'
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{t('Streaming active connections')}</FormLabel>
                  <FormDescription>
                    {t(
                      'Maximum active streaming relay connections per user. Use 0 to disable.'
                    )}
                  </FormDescription>
                  <FormControl>
                    <Input
                      type='number'
                      min='0'
                      max='1000000'
                      {...safeNumberFieldProps(field)}
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
          </div>

          <FormField
            control={form.control}
            name='RelayAttackModeEnabled'
            render={({ field }) => (
              <SettingsSwitchItem>
                <SettingsSwitchContent>
                  <FormLabel>{t('Enable relay attack mode')}</FormLabel>
                  <FormDescription>
                    {t(
                      'Temporarily tighten relay rate, body, compression, and active connection limits during an attack.'
                    )}
                  </FormDescription>
                </SettingsSwitchContent>
                <FormControl>
                  <Switch
                    checked={field.value}
                    onCheckedChange={field.onChange}
                  />
                </FormControl>
              </SettingsSwitchItem>
            )}
          />

          <div className='grid gap-4 md:grid-cols-3'>
            <FormField
              control={form.control}
              name='AttackModeRateLimitPercent'
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{t('Attack mode rate percent')}</FormLabel>
                  <FormDescription>
                    {t('Percent of normal rate limits to keep.')}
                  </FormDescription>
                  <FormControl>
                    <Input
                      type='number'
                      min='1'
                      max='100'
                      {...safeNumberFieldProps(field)}
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
            <FormField
              control={form.control}
              name='AttackModeBodyLimitPercent'
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{t('Attack mode body percent')}</FormLabel>
                  <FormDescription>
                    {t('Percent of normal body limits to keep.')}
                  </FormDescription>
                  <FormControl>
                    <Input
                      type='number'
                      min='1'
                      max='100'
                      {...safeNumberFieldProps(field)}
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
            <FormField
              control={form.control}
              name='AttackModeActiveConnLimitPercent'
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{t('Attack mode connection percent')}</FormLabel>
                  <FormDescription>
                    {t('Percent of normal active connection limits to keep.')}
                  </FormDescription>
                  <FormControl>
                    <Input
                      type='number'
                      min='1'
                      max='100'
                      {...safeNumberFieldProps(field)}
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
            <FormField
              control={form.control}
              name='AttackModeCompressedMaxRatio'
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{t('Attack mode compressed ratio')}</FormLabel>
                  <FormDescription>
                    {t(
                      'Compressed expansion ratio used while attack mode is enabled.'
                    )}
                  </FormDescription>
                  <FormControl>
                    <Input
                      type='number'
                      min='1'
                      max='10000'
                      {...safeNumberFieldProps(field)}
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
            <FormField
              control={form.control}
              name='AttackModeResponseBodyLimitMB'
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{t('Attack mode response MB')}</FormLabel>
                  <FormDescription>
                    {t(
                      'Optional response body cap in MB while attack mode is enabled. Use 0 to disable.'
                    )}
                  </FormDescription>
                  <FormControl>
                    <Input
                      type='number'
                      min='0'
                      max='1024'
                      {...safeNumberFieldProps(field)}
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
          </div>

          <FormField
            control={form.control}
            name='AttackModeDisableModels'
            render={({ field }) => (
              <SettingsSwitchItem>
                <SettingsSwitchContent>
                  <FormLabel>
                    {t('Disable model listing in attack mode')}
                  </FormLabel>
                  <FormDescription>
                    {t(
                      'Temporarily reject model listing endpoints while relay attack mode is enabled.'
                    )}
                  </FormDescription>
                </SettingsSwitchContent>
                <FormControl>
                  <Switch
                    checked={field.value}
                    onCheckedChange={field.onChange}
                  />
                </FormControl>
              </SettingsSwitchItem>
            )}
          />
        </SettingsForm>
      </Form>
    </SettingsSection>
  )
}
