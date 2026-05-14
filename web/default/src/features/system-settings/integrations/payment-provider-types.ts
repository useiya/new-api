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
export type PaymentProviderInstance = {
  id?: number
  provider_key: string
  name: string
  config: Record<string, string>
  supported_types: string
  enabled: boolean
  payment_mode: string
  sort_order: number
  limits: string
  refund_enabled: boolean
  allow_user_refund: boolean
}

export type PaymentProviderApiResponse<T> = {
  success: boolean
  message?: string
  data?: T
}
