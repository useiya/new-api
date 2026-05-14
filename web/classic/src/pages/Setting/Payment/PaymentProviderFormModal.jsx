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

import React from 'react';
import {
  Col,
  Input,
  InputNumber,
  Modal,
  Row,
  Select,
  Switch,
  TextArea,
  Typography,
} from '@douyinfe/semi-ui';
import { useTranslation } from 'react-i18next';
import {
  PAYMENT_MODE_OPTIONS,
  PAYMENT_TYPE_OPTIONS,
  PROVIDER_OPTIONS,
  PROVIDER_TEMPLATES,
  createProviderDraft,
} from './paymentProviderTemplates';

const { Text } = Typography;

export default function PaymentProviderFormModal({
  visible,
  draft,
  saving,
  onCancel,
  onChange,
  onSubmit,
}) {
  const { t } = useTranslation();
  if (!draft) return null;

  const updateField = (field, value) => onChange({ ...draft, [field]: value });
  const updateConfig = (key, value) =>
    updateField('config', { ...(draft.config || {}), [key]: value });

  const updateProviderKey = (providerKey) => {
    const next = createProviderDraft(providerKey);
    onChange({ ...next, id: draft.id });
  };

  return (
    <Modal
      title={draft.id ? t('编辑支付服务商') : t('新增支付服务商')}
      visible={visible}
      onOk={onSubmit}
      onCancel={onCancel}
      okText={t('保存')}
      cancelText={t('取消')}
      confirmLoading={saving}
      width={900}
    >
      <Row gutter={16}>
        <Col xs={24} sm={24} md={12} lg={12} xl={12}>
          <LabeledField label={t('服务商类型')}>
            <Select
              value={draft.provider_key}
              onChange={updateProviderKey}
              style={{ width: '100%' }}
            >
              {PROVIDER_OPTIONS.map((option) => (
                <Select.Option key={option.value} value={option.value}>
                  {t(option.label)}
                </Select.Option>
              ))}
            </Select>
          </LabeledField>
        </Col>
        <Col xs={24} sm={24} md={12} lg={12} xl={12}>
          <LabeledField label={t('显示名称')}>
            <Input
              value={draft.name}
              onChange={(value) => updateField('name', value)}
              placeholder={t('例如：官方支付宝')}
            />
          </LabeledField>
        </Col>
      </Row>
      <Row gutter={16} style={{ marginTop: 16 }}>
        <Col xs={24} sm={24} md={12} lg={12} xl={12}>
          <LabeledField label={t('支持支付方式')}>
            <Select
              multiple
              value={draft.supported_types}
              onChange={(value) => updateField('supported_types', value || [])}
              style={{ width: '100%' }}
            >
              {PAYMENT_TYPE_OPTIONS.map((option) => (
                <Select.Option key={option.value} value={option.value}>
                  {t(option.label)}
                </Select.Option>
              ))}
            </Select>
          </LabeledField>
        </Col>
        <Col xs={24} sm={24} md={6} lg={6} xl={6}>
          <LabeledField label={t('支付模式')}>
            <Select
              value={draft.payment_mode}
              onChange={(value) => updateField('payment_mode', value)}
              style={{ width: '100%' }}
            >
              {PAYMENT_MODE_OPTIONS.map((option) => (
                <Select.Option key={option.value} value={option.value}>
                  {t(option.label)}
                </Select.Option>
              ))}
            </Select>
          </LabeledField>
        </Col>
        <Col xs={24} sm={24} md={6} lg={6} xl={6}>
          <LabeledField label={t('排序')}>
            <InputNumber
              value={draft.sort_order}
              onChange={(value) => updateField('sort_order', value)}
              style={{ width: '100%' }}
            />
          </LabeledField>
        </Col>
      </Row>
      <ProviderConfigFields draft={draft} updateConfig={updateConfig} />
      <Row gutter={16} style={{ marginTop: 16 }}>
        <Col xs={24} sm={24} md={8} lg={8} xl={8}>
          <SwitchRow
            label={t('启用服务商')}
            checked={draft.enabled}
            onChange={(checked) => updateField('enabled', checked)}
          />
        </Col>
        <Col xs={24} sm={24} md={8} lg={8} xl={8}>
          <SwitchRow
            label={t('允许退款')}
            checked={draft.refund_enabled}
            onChange={(checked) => updateField('refund_enabled', checked)}
          />
        </Col>
        <Col xs={24} sm={24} md={8} lg={8} xl={8}>
          <SwitchRow
            label={t('允许用户退款')}
            checked={draft.allow_user_refund}
            onChange={(checked) => updateField('allow_user_refund', checked)}
          />
        </Col>
      </Row>
      <LabeledField label={t('限额配置')} style={{ marginTop: 16 }}>
        <TextArea
          value={draft.limits}
          onChange={(value) => updateField('limits', value)}
          placeholder={t('可留空，或填写后端支持的限额 JSON')}
          autosize
        />
      </LabeledField>
    </Modal>
  );
}

function ProviderConfigFields({ draft, updateConfig }) {
  const { t } = useTranslation();
  const fields = PROVIDER_TEMPLATES[draft.provider_key]?.fields || [];

  return (
    <Row gutter={16} style={{ marginTop: 16 }}>
      {fields.map((field) => (
        <Col key={field.key} xs={24} sm={24} md={field.textarea ? 24 : 12}>
          <LabeledField label={t(field.label)} style={{ marginBottom: 16 }}>
            {field.textarea ? (
              <TextArea
                value={draft.config?.[field.key] || ''}
                onChange={(value) => updateConfig(field.key, value)}
                placeholder={field.secret ? t('留空保留原值') : undefined}
                autosize
              />
            ) : (
              <Input
                value={draft.config?.[field.key] || ''}
                onChange={(value) => updateConfig(field.key, value)}
                placeholder={field.secret ? t('留空保留原值') : undefined}
                type={field.secret ? 'password' : 'text'}
              />
            )}
          </LabeledField>
        </Col>
      ))}
    </Row>
  );
}

function LabeledField({ label, children, style }) {
  return (
    <div style={style}>
      <Text strong className='block mb-2'>
        {label}
      </Text>
      {children}
    </div>
  );
}

function SwitchRow({ label, checked, onChange }) {
  return (
    <div className='flex items-center justify-between rounded border p-3'>
      <Text>{label}</Text>
      <Switch checked={checked} onChange={onChange} />
    </div>
  );
}
