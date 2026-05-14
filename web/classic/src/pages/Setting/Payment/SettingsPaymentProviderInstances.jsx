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

import React, { useEffect, useState } from 'react';
import { Banner, Button, Popconfirm, Space, Table, Tag } from '@douyinfe/semi-ui';
import { CreditCard, Plus, Trash2 } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { API, showError, showSuccess } from '../../../helpers';
import PaymentProviderFormModal from './PaymentProviderFormModal';
import {
  PAYMENT_PROVIDER_API_PATH,
  PROVIDER_OPTIONS,
  PROVIDER_TEMPLATES,
  buildProviderPayload,
  createProviderDraft,
  normalizeProviderDraft,
} from './paymentProviderTemplates';

export default function SettingsPaymentProviderInstances() {
  const { t } = useTranslation();
  const [providers, setProviders] = useState([]);
  const [loading, setLoading] = useState(false);
  const [saving, setSaving] = useState(false);
  const [modalVisible, setModalVisible] = useState(false);
  const [draft, setDraft] = useState(null);

  const fetchProviders = async () => {
    setLoading(true);
    try {
      const res = await API.get(PAYMENT_PROVIDER_API_PATH);
      if (res.data.success) {
        setProviders(res.data.data || []);
        return;
      }
      showError(res.data.message);
    } catch (error) {
      showError(t('获取支付服务商失败'));
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchProviders();
  }, []);

  const columns = providerColumns(t, openEdit, deleteProvider);

  function openCreate(providerKey) {
    setDraft(createProviderDraft(providerKey));
    setModalVisible(true);
  }

  function openEdit(provider) {
    setDraft(normalizeProviderDraft(provider));
    setModalVisible(true);
  }

  async function saveProvider() {
    if (!validateDraft(draft, t)) return;
    setSaving(true);
    try {
      const payload = buildProviderPayload(draft);
      const request = draft.id
        ? API.put(`${PAYMENT_PROVIDER_API_PATH}${draft.id}`, payload)
        : API.post(PAYMENT_PROVIDER_API_PATH, payload);
      const res = await request;
      if (!res.data.success) {
        showError(res.data.message);
        return;
      }
      showSuccess(t('保存成功'));
      setModalVisible(false);
      await fetchProviders();
    } catch (error) {
      showError(t('保存支付服务商失败'));
    } finally {
      setSaving(false);
    }
  }

  async function deleteProvider(provider) {
    if (!provider?.id) return;
    setLoading(true);
    try {
      const res = await API.delete(`${PAYMENT_PROVIDER_API_PATH}${provider.id}`);
      if (!res.data.success) {
        showError(res.data.message);
        return;
      }
      showSuccess(t('删除成功'));
      await fetchProviders();
    } catch (error) {
      showError(t('删除支付服务商失败'));
    } finally {
      setLoading(false);
    }
  }

  return (
    <>
      <Banner
        type='info'
        icon={<CreditCard size={16} />}
        description={t(
          '服务商实例用于保存 EasyPay、官方支付宝、官方微信的商户参数。敏感字段在读取时不会回显，编辑时留空会保留原值。',
        )}
        style={{ marginBottom: 16 }}
      />
      <Space wrap style={{ marginBottom: 16 }}>
        {PROVIDER_OPTIONS.map((option) => (
          <Button
            key={option.value}
            icon={<Plus size={14} />}
            onClick={() => openCreate(option.value)}
          >
            {t('新增')} {t(option.label)}
          </Button>
        ))}
      </Space>
      <Table
        columns={columns}
        dataSource={providers}
        loading={loading}
        rowKey='id'
        pagination={false}
        scroll={{ x: 'max-content' }}
      />
      <PaymentProviderFormModal
        visible={modalVisible}
        draft={draft}
        saving={saving}
        onCancel={() => setModalVisible(false)}
        onChange={setDraft}
        onSubmit={saveProvider}
      />
    </>
  );
}

function providerColumns(t, openEdit, deleteProvider) {
  return [
    {
      title: t('名称'),
      dataIndex: 'name',
      render: (text, record) => text || record.provider_key,
    },
    {
      title: t('类型'),
      dataIndex: 'provider_key',
      render: (text) => PROVIDER_TEMPLATES[text]?.label || text,
    },
    { title: t('支持方式'), dataIndex: 'supported_types' },
    { title: t('支付模式'), dataIndex: 'payment_mode' },
    { title: t('排序'), dataIndex: 'sort_order' },
    {
      title: t('状态'),
      dataIndex: 'enabled',
      render: (enabled) => (
        <Tag color={enabled ? 'green' : 'grey'}>
          {enabled ? t('已启用') : t('已停用')}
        </Tag>
      ),
    },
    {
      title: t('操作'),
      render: (_, record) => (
        <Space>
          <Button size='small' onClick={() => openEdit(record)}>
            {t('编辑')}
          </Button>
          <Popconfirm
            title={t('确认删除该支付服务商？')}
            onConfirm={() => deleteProvider(record)}
          >
            <Button size='small' type='danger' icon={<Trash2 size={14} />}>
              {t('删除')}
            </Button>
          </Popconfirm>
        </Space>
      ),
    },
  ];
}

function validateDraft(draft, t) {
  if (!draft?.provider_key) {
    showError(t('请选择服务商类型'));
    return false;
  }
  if (!draft.name?.trim()) {
    showError(t('请填写显示名称'));
    return false;
  }
  if (!draft.supported_types?.length) {
    showError(t('请选择支持支付方式'));
    return false;
  }
  return true;
}
