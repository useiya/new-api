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
import {
  Activity,
  Gauge,
  KeyRound,
  LineChart,
  Shield,
  Wallet,
} from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { AnimateInView } from '@/components/animate-in-view'

interface FeaturesProps {
  className?: string
}

export function Features(_props: FeaturesProps) {
  const { t } = useTranslation()

  const features = [
    {
      id: 'gateway',
      num: '01',
      title: t('Unified model access'),
      desc: t('Keep one API surface while routing across upstream providers.'),
      icon: <KeyRound className='size-4' />,
    },
    {
      id: 'observability',
      num: '02',
      title: t('Usage observability'),
      desc: t(
        'Track spend, requests, latency, and failure patterns in one place.'
      ),
      icon: <LineChart className='size-4' />,
    },
    {
      id: 'billing',
      num: '03',
      title: t('Quota and billing control'),
      desc: t('Make cost visible before it becomes an operational problem.'),
      icon: <Wallet className='size-4' />,
    },
    {
      id: 'resilience',
      num: '04',
      title: t('Resilient routing'),
      desc: t(
        'Use health, groups, and limits to keep critical traffic stable.'
      ),
      icon: <Activity className='size-4' />,
    },
  ]

  const additionalFeatures = [
    {
      icon: <Gauge className='size-4' strokeWidth={1.5} />,
      title: t('Performance guardrails'),
      desc: t('Keep latency and throughput visible while traffic grows.'),
    },
    {
      icon: <Shield className='size-4' strokeWidth={1.5} />,
      title: t('Access governance'),
      desc: t('Centralize credentials, permissions, and audit-ready settings.'),
    },
  ]

  return (
    <section className='relative z-10 px-6 pt-6 pb-10 md:pt-8 md:pb-12'>
      <div className='mx-auto max-w-6xl'>
        <AnimateInView className='mb-8 max-w-2xl'>
          <p className='console-section-kicker mb-3'>{t('Core Features')}</p>
          <h2 className='text-2xl leading-tight font-semibold tracking-tight md:text-3xl'>
            {t('Built for daily operations, not one-time demos')}
          </h2>
        </AnimateInView>

        <div className='grid gap-3 md:grid-cols-4'>
          {features.map((f, i) => (
            <AnimateInView
              key={f.id}
              delay={i * 100}
              animation='fade-up'
              className='console-surface hover:bg-accent/40 p-5 transition-colors duration-200'
            >
              <div className='mb-4 flex items-center justify-between'>
                <span className='text-muted-foreground bg-muted rounded-md border px-2 py-1 text-[10px] font-semibold tabular-nums'>
                  {f.num}
                </span>
                <span className='text-muted-foreground bg-background flex size-8 items-center justify-center rounded-lg border'>
                  {f.icon}
                </span>
              </div>
              <h3 className='text-sm font-semibold'>{f.title}</h3>
              <p className='text-muted-foreground mt-2 text-sm leading-6'>
                {f.desc}
              </p>
            </AnimateInView>
          ))}
        </div>

        <div className='mt-4 grid gap-3 md:grid-cols-2'>
          {additionalFeatures.map((f, i) => (
            <AnimateInView
              key={f.title}
              delay={i * 100}
              animation='fade-up'
              className='console-surface flex items-start gap-3 p-5'
            >
              <div className='text-muted-foreground bg-muted flex size-9 shrink-0 items-center justify-center rounded-lg border'>
                {f.icon}
              </div>
              <div>
                <h3 className='text-sm font-semibold'>{f.title}</h3>
                <p className='text-muted-foreground mt-1 text-sm leading-6'>
                  {f.desc}
                </p>
              </div>
            </AnimateInView>
          ))}
        </div>
      </div>
    </section>
  )
}
