/*
Copyright (C) 2025 QuantumNous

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

export const PAYMENT_PROVIDER_API_PATH = '/api/payment/providers/';

export const ALIPAY_SOURCE_OPTIONS = [
  { value: '', label: '未配置（默认易支付）' },
  { value: 'official_alipay', label: '官方支付宝' },
  { value: 'easypay_alipay', label: '易支付支付宝' },
];

export const WXPAY_SOURCE_OPTIONS = [
  { value: '', label: '未配置（默认易支付）' },
  { value: 'official_wxpay', label: '官方微信支付' },
  { value: 'easypay_wxpay', label: '易支付微信' },
];

export const PAYMENT_TYPE_OPTIONS = [
  { value: 'alipay', label: '支付宝' },
  { value: 'wxpay', label: '微信支付' },
];

export const PAYMENT_MODE_OPTIONS = [
  { value: '', label: '默认' },
  { value: 'qrcode', label: '扫码支付' },
  { value: 'h5', label: 'H5 支付' },
  { value: 'jsapi', label: 'JSAPI 支付' },
];

export const PROVIDER_TEMPLATES = {
  epay: {
    provider_key: 'epay',
    label: 'EasyPay',
    name: 'EasyPay',
    supported_types: ['alipay', 'wxpay'],
    payment_mode: 'qrcode',
    config: { pid: '', pkey: '', apiBase: '', cidAlipay: '', cidWxpay: '' },
    fields: [
      { key: 'pid', label: '商户 ID', secret: false },
      { key: 'pkey', label: 'API 密钥', secret: true },
      { key: 'apiBase', label: '支付地址', secret: false },
      { key: 'cidAlipay', label: '支付宝通道 ID', secret: false },
      { key: 'cidWxpay', label: '微信通道 ID', secret: false },
    ],
  },
  alipay: {
    provider_key: 'alipay',
    label: '官方支付宝',
    name: 'Alipay Direct',
    supported_types: ['alipay'],
    payment_mode: '',
    config: { appId: '', privateKey: '', publicKey: '' },
    fields: [
      { key: 'appId', label: 'App ID', secret: false },
      { key: 'privateKey', label: '应用私钥', secret: true, textarea: true },
      { key: 'publicKey', label: '支付宝公钥', secret: true, textarea: true },
    ],
  },
  wxpay: {
    provider_key: 'wxpay',
    label: '官方微信支付',
    name: 'WeChat Pay Direct',
    supported_types: ['wxpay'],
    payment_mode: '',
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
    fields: [
      { key: 'appId', label: 'App ID', secret: false },
      { key: 'mchId', label: '商户号', secret: false },
      { key: 'privateKey', label: '商户私钥', secret: true, textarea: true },
      { key: 'apiV3Key', label: 'API v3 密钥', secret: true },
      { key: 'certSerial', label: '商户证书序列号', secret: false },
      { key: 'publicKey', label: '微信支付公钥', secret: true, textarea: true },
      { key: 'publicKeyId', label: '微信支付公钥 ID', secret: false },
      { key: 'mpAppId', label: '公众号 App ID', secret: false },
      { key: 'h5AppName', label: 'H5 应用名称', secret: false },
      { key: 'h5AppUrl', label: 'H5 应用 URL', secret: false },
    ],
  },
};

export const PROVIDER_OPTIONS = Object.values(PROVIDER_TEMPLATES).map(
  (template) => ({
    value: template.provider_key,
    label: template.label,
  }),
);

export function createProviderDraft(providerKey = 'epay') {
  const template = PROVIDER_TEMPLATES[providerKey] || PROVIDER_TEMPLATES.epay;
  return {
    provider_key: template.provider_key,
    name: template.name,
    supported_types: [...template.supported_types],
    payment_mode: template.payment_mode,
    sort_order: 0,
    limits: '',
    enabled: true,
    refund_enabled: false,
    allow_user_refund: false,
    config: { ...template.config },
  };
}

export function normalizeProviderDraft(provider) {
  const providerKey = provider.provider_key || 'epay';
  const draft = createProviderDraft(providerKey);
  return {
    ...draft,
    ...provider,
    supported_types: splitSupportedTypes(provider.supported_types),
    config: { ...draft.config, ...(provider.config || {}) },
  };
}

export function buildProviderPayload(draft) {
  return {
    provider_key: draft.provider_key,
    name: draft.name.trim(),
    supported_types: draft.supported_types.join(','),
    payment_mode: draft.payment_mode || '',
    sort_order: Number(draft.sort_order) || 0,
    limits: draft.limits || '',
    enabled: !!draft.enabled,
    refund_enabled: !!draft.refund_enabled,
    allow_user_refund: !!draft.allow_user_refund,
    config: trimConfigValues(draft.config),
  };
}

export function splitSupportedTypes(value) {
  if (Array.isArray(value)) {
    return value;
  }
  return String(value || '')
    .split(',')
    .map((item) => item.trim())
    .filter(Boolean);
}

function trimConfigValues(config) {
  return Object.entries(config || {}).reduce((result, [key, value]) => {
    result[key] = String(value || '').trim();
    return result;
  }, {});
}
