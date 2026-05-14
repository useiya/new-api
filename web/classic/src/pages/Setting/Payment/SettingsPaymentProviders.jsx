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
import { Form } from '@douyinfe/semi-ui';
import { useTranslation } from 'react-i18next';
import SettingsPaymentMethodRouting from './SettingsPaymentMethodRouting';
import SettingsPaymentProviderInstances from './SettingsPaymentProviderInstances';

export default function SettingsPaymentProviders(props) {
  const { t } = useTranslation();
  const sectionTitle = props.hideSectionTitle
    ? undefined
    : t('支付宝/微信设置');

  return (
    <>
      {sectionTitle && <Form.Section text={sectionTitle} />}
      <SettingsPaymentMethodRouting
        options={props.options}
        refresh={props.refresh}
      />
      <Form.Section text={t('支付服务商实例')}>
        <SettingsPaymentProviderInstances />
      </Form.Section>
    </>
  );
}
