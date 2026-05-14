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
  PaymentProviderApiResponse,
  PaymentProviderInstance,
} from './payment-provider-types'

const PAYMENT_PROVIDER_API_PATH = '/api/payment/providers/'

export async function fetchProviders() {
  const res = await api.get<
    PaymentProviderApiResponse<PaymentProviderInstance[]>
  >(PAYMENT_PROVIDER_API_PATH)
  return res.data.data || []
}

export async function saveProvider(provider: PaymentProviderInstance) {
  const payload = {
    ...provider,
    id: undefined,
  }
  if (provider.id) {
    const res = await api.put<
      PaymentProviderApiResponse<PaymentProviderInstance>
    >(`${PAYMENT_PROVIDER_API_PATH}${provider.id}`, payload)
    return res.data
  }
  const res = await api.post<
    PaymentProviderApiResponse<PaymentProviderInstance>
  >(PAYMENT_PROVIDER_API_PATH, payload)
  return res.data
}

export async function deleteProvider(id: number) {
  const res = await api.delete<PaymentProviderApiResponse<null>>(
    `${PAYMENT_PROVIDER_API_PATH}${id}`
  )
  return res.data
}
