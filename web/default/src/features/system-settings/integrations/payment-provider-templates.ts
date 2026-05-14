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
import type { PaymentProviderInstance } from './payment-provider-types'

export const PROVIDER_TEMPLATES: Record<string, PaymentProviderInstance> = {
  easypay: {
    provider_key: 'easypay',
    name: 'EasyPay',
    config: { pid: '', pkey: '', apiBase: '', cidAlipay: '', cidWxpay: '' },
    supported_types: 'alipay,wxpay',
    enabled: true,
    payment_mode: 'qrcode',
    sort_order: 0,
    limits: '',
    refund_enabled: false,
    allow_user_refund: false,
  },
  alipay: {
    provider_key: 'alipay',
    name: 'Alipay Direct',
    config: { appId: '', privateKey: '', publicKey: '' },
    supported_types: 'alipay',
    enabled: true,
    payment_mode: '',
    sort_order: 0,
    limits: '',
    refund_enabled: false,
    allow_user_refund: false,
  },
  wxpay: {
    provider_key: 'wxpay',
    name: 'WeChat Pay Direct',
    config: {
      appId: '',
      mchId: '',
      privateKey: '',
      apiV3Key: '',
      certSerial: '',
      publicKey: '',
      publicKeyId: '',
      mpAppId: '',
      h5AppName: '',
      h5AppUrl: '',
    },
    supported_types: 'wxpay',
    enabled: true,
    payment_mode: '',
    sort_order: 0,
    limits: '',
    refund_enabled: false,
    allow_user_refund: false,
  },
}

export function cloneTemplate(providerKey: string): PaymentProviderInstance {
  return JSON.parse(JSON.stringify(PROVIDER_TEMPLATES[providerKey]))
}

export function formatConfig(config: Record<string, string>) {
  return JSON.stringify(config || {}, null, 2)
}
