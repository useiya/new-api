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

import React, { useEffect, useRef, useState } from 'react';
import { Banner, Button, Col, Form, Row, Spin } from '@douyinfe/semi-ui';
import { Route } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { API, showError, showSuccess } from '../../../helpers';
import {
  ALIPAY_SOURCE_OPTIONS,
  WXPAY_SOURCE_OPTIONS,
} from './paymentProviderTemplates';

const DEFAULT_INPUTS = {
  payment_visible_method_alipay_source: '',
  payment_visible_method_wxpay_source: '',
  payment_visible_method_alipay_enabled: false,
  payment_visible_method_wxpay_enabled: false,
};

export default function SettingsPaymentMethodRouting({ options, refresh }) {
  const { t } = useTranslation();
  const [inputs, setInputs] = useState(DEFAULT_INPUTS);
  const [loading, setLoading] = useState(false);
  const formApiRef = useRef(null);

  useEffect(() => {
    const nextInputs = { ...DEFAULT_INPUTS, ...(options || {}) };
    setInputs(nextInputs);
    formApiRef.current && formApiRef.current.setValues(nextInputs);
  }, [options]);

  const submitRouting = async () => {
    setLoading(true);
    try {
      const requestQueue = Object.keys(DEFAULT_INPUTS).map((key) =>
        API.put('/api/option/', { key, value: inputs[key] }),
      );
      const results = await Promise.all(requestQueue);
      const failed = results.filter((res) => !res.data.success);
      if (failed.length > 0) {
        failed.forEach((res) => showError(res.data.message));
        return;
      }
      showSuccess(t('更新成功'));
      refresh && refresh();
    } catch (error) {
      showError(t('更新失败'));
    } finally {
      setLoading(false);
    }
  };

  return (
    <Spin spinning={loading}>
      <Form
        initValues={inputs}
        onValueChange={setInputs}
        getFormApi={(api) => (formApiRef.current = api)}
      >
        <Form.Section text={t('支付入口')}>
          <Banner
            type='info'
            icon={<Route size={16} />}
            description={t(
              '这里控制用户充值页上的支付宝、微信按钮是否展示，以及点击按钮后走易支付还是官方支付服务商。',
            )}
            style={{ marginBottom: 16 }}
          />
          <Row gutter={{ xs: 8, sm: 16, md: 24, lg: 24, xl: 24, xxl: 24 }}>
            <Col xs={24} sm={24} md={12} lg={12} xl={12}>
              <Form.Select
                field='payment_visible_method_alipay_source'
                label={t('支付宝来源')}
                style={{ width: '100%' }}
              >
                {ALIPAY_SOURCE_OPTIONS.map((option) => (
                  <Form.Select.Option key={option.value} value={option.value}>
                    {t(option.label)}
                  </Form.Select.Option>
                ))}
              </Form.Select>
            </Col>
            <Col xs={24} sm={24} md={12} lg={12} xl={12}>
              <Form.Select
                field='payment_visible_method_wxpay_source'
                label={t('微信支付来源')}
                style={{ width: '100%' }}
              >
                {WXPAY_SOURCE_OPTIONS.map((option) => (
                  <Form.Select.Option key={option.value} value={option.value}>
                    {t(option.label)}
                  </Form.Select.Option>
                ))}
              </Form.Select>
            </Col>
          </Row>
          <Row
            gutter={{ xs: 8, sm: 16, md: 24, lg: 24, xl: 24, xxl: 24 }}
            style={{ marginTop: 16 }}
          >
            <Col xs={24} sm={24} md={12} lg={12} xl={12}>
              <Form.Switch
                field='payment_visible_method_alipay_enabled'
                checkedText='｜'
                uncheckedText='〇'
                label={t('启用支付宝按钮')}
              />
            </Col>
            <Col xs={24} sm={24} md={12} lg={12} xl={12}>
              <Form.Switch
                field='payment_visible_method_wxpay_enabled'
                checkedText='｜'
                uncheckedText='〇'
                label={t('启用微信支付按钮')}
              />
            </Col>
          </Row>
          <Button onClick={submitRouting} style={{ marginTop: 16 }}>
            {t('保存支付入口')}
          </Button>
        </Form.Section>
      </Form>
    </Spin>
  );
}
