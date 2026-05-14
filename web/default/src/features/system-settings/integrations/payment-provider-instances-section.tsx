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
import * as React from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Plus, Save, Trash2 } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Switch } from '@/components/ui/switch'
import { Textarea } from '@/components/ui/textarea'
import {
  deleteProvider,
  fetchProviders,
  saveProvider,
} from './payment-provider-api'
import {
  cloneTemplate,
  formatConfig,
  PROVIDER_TEMPLATES,
} from './payment-provider-templates'
import type { PaymentProviderInstance } from './payment-provider-types'

export function PaymentProviderInstancesSection() {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const [draft, setDraft] = React.useState<PaymentProviderInstance>(
    cloneTemplate('easypay')
  )
  const [configText, setConfigText] = React.useState(formatConfig(draft.config))

  const providers = useQuery({
    queryKey: ['payment-provider-instances'],
    queryFn: fetchProviders,
  })

  const saveMutation = useMutation({
    mutationFn: saveProvider,
    onSuccess: (res) => {
      if (!res.success) {
        toast.error(res.message || t('Failed to save provider'))
        return
      }
      toast.success(t('Provider saved successfully'))
      queryClient.invalidateQueries({
        queryKey: ['payment-provider-instances'],
      })
    },
  })

  const deleteMutation = useMutation({
    mutationFn: deleteProvider,
    onSuccess: (res) => {
      if (!res.success) {
        toast.error(res.message || t('Failed to delete provider'))
        return
      }
      toast.success(t('Provider deleted successfully'))
      queryClient.invalidateQueries({
        queryKey: ['payment-provider-instances'],
      })
    },
  })

  const selectProvider = (provider: PaymentProviderInstance) => {
    setDraft({ ...provider, config: provider.config || {} })
    setConfigText(formatConfig(provider.config || {}))
  }

  const startNew = (providerKey: string) => {
    const next = cloneTemplate(providerKey)
    setDraft(next)
    setConfigText(formatConfig(next.config))
  }

  const submit = () => {
    let parsed: Record<string, string>
    try {
      parsed = JSON.parse(configText)
    } catch {
      toast.error(t('Provider config must be valid JSON'))
      return
    }
    saveMutation.mutate({ ...draft, config: parsed })
  }

  return (
    <div className='space-y-4'>
      <div>
        <h3 className='text-lg font-medium'>{t('Payment Providers')}</h3>
        <p className='text-muted-foreground text-sm'>
          {t(
            'Manage EasyPay, Alipay Direct, and WeChat Pay Direct provider instances'
          )}
        </p>
      </div>

      <div className='grid gap-4 lg:grid-cols-[minmax(220px,0.75fr)_minmax(0,1.25fr)]'>
        <div className='rounded-lg border'>
          <div className='border-b p-3'>
            <div className='flex flex-wrap gap-2'>
              {Object.keys(PROVIDER_TEMPLATES).map((key) => (
                <Button
                  key={key}
                  type='button'
                  variant='outline'
                  size='sm'
                  onClick={() => startNew(key)}
                >
                  <Plus className='mr-2 h-3 w-3' />
                  {key}
                </Button>
              ))}
            </div>
          </div>
          <div className='divide-y'>
            {(providers.data || []).map((provider) => (
              <button
                key={provider.id}
                type='button'
                className='hover:bg-muted/60 flex w-full items-center justify-between gap-3 p-3 text-left'
                onClick={() => selectProvider(provider)}
              >
                <span className='min-w-0'>
                  <span className='block truncate text-sm font-medium'>
                    {provider.name || provider.provider_key}
                  </span>
                  <span className='text-muted-foreground block text-xs'>
                    {provider.provider_key} · {provider.supported_types}
                  </span>
                </span>
                <span className='text-muted-foreground text-xs'>
                  {provider.enabled ? t('Enabled') : t('Disabled')}
                </span>
              </button>
            ))}
            {!providers.isLoading && (providers.data || []).length === 0 && (
              <div className='text-muted-foreground p-4 text-sm'>
                {t('No payment providers configured')}
              </div>
            )}
          </div>
        </div>

        <div className='space-y-4 rounded-lg border p-4'>
          <div className='grid gap-4 md:grid-cols-2'>
            <label className='space-y-2 text-sm'>
              <span className='font-medium'>{t('Provider type')}</span>
              <Input
                value={draft.provider_key}
                onChange={(event) =>
                  setDraft({ ...draft, provider_key: event.target.value })
                }
              />
            </label>
            <label className='space-y-2 text-sm'>
              <span className='font-medium'>{t('Provider name')}</span>
              <Input
                value={draft.name}
                onChange={(event) =>
                  setDraft({ ...draft, name: event.target.value })
                }
              />
            </label>
            <label className='space-y-2 text-sm'>
              <span className='font-medium'>{t('Supported types')}</span>
              <Input
                value={draft.supported_types}
                onChange={(event) =>
                  setDraft({ ...draft, supported_types: event.target.value })
                }
              />
            </label>
            <label className='space-y-2 text-sm'>
              <span className='font-medium'>{t('Payment mode')}</span>
              <Input
                value={draft.payment_mode}
                onChange={(event) =>
                  setDraft({ ...draft, payment_mode: event.target.value })
                }
              />
            </label>
          </div>

          <label className='space-y-2 text-sm'>
            <span className='font-medium'>{t('Provider config JSON')}</span>
            <Textarea
              rows={10}
              value={configText}
              onChange={(event) => setConfigText(event.target.value)}
            />
          </label>

          <div className='flex flex-wrap items-center justify-between gap-3'>
            <label className='flex items-center gap-2 text-sm'>
              <Switch
                checked={draft.enabled}
                onCheckedChange={(enabled) => setDraft({ ...draft, enabled })}
              />
              {t('Enabled')}
            </label>
            <div className='flex gap-2'>
              {draft.id ? (
                <Button
                  type='button'
                  variant='destructive'
                  onClick={() => deleteMutation.mutate(draft.id as number)}
                  disabled={deleteMutation.isPending}
                >
                  <Trash2 className='mr-2 h-4 w-4' />
                  {t('Delete')}
                </Button>
              ) : null}
              <Button
                type='button'
                onClick={submit}
                disabled={saveMutation.isPending}
              >
                <Save className='mr-2 h-4 w-4' />
                {saveMutation.isPending ? t('Saving...') : t('Save provider')}
              </Button>
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}
