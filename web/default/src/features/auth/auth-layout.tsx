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
import { Link } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'
import { useSystemConfig } from '@/hooks/use-system-config'
import { Skeleton } from '@/components/ui/skeleton'

type AuthLayoutProps = {
  children: React.ReactNode
}

export function AuthLayout({ children }: AuthLayoutProps) {
  const { t } = useTranslation()
  const { systemName, logo, loading } = useSystemConfig()

  return (
    <div className='from-background via-background to-muted/40 relative min-h-svh bg-linear-to-b'>
      <Link
        to='/'
        className='absolute top-5 left-5 z-10 flex items-center gap-2.5 rounded-lg px-1.5 py-1 transition-opacity hover:opacity-80 sm:top-8 sm:left-8'
      >
        <div className='relative h-8 w-8 overflow-hidden rounded-lg border'>
          {loading ? (
            <Skeleton className='absolute inset-0 rounded-lg' />
          ) : (
            <img
              src={logo}
              alt={t('Logo')}
              className='h-8 w-8 rounded-lg object-cover'
            />
          )}
        </div>
        {loading ? (
          <Skeleton className='h-6 w-24' />
        ) : (
          <h1 className='text-base font-semibold tracking-tight sm:text-lg'>
            {systemName}
          </h1>
        )}
      </Link>
      <div className='container flex min-h-svh items-center justify-center px-4 py-20 sm:px-6'>
        <div className='grid w-full max-w-5xl gap-8 lg:grid-cols-[minmax(0,0.9fr)_minmax(420px,0.8fr)] lg:items-center'>
          <div className='hidden lg:block'>
            <div className='space-y-5'>
              <p className='text-primary text-[11px] font-semibold tracking-[0.18em] uppercase'>
                {t('Unified AI gateway')}
              </p>
              <h2 className='max-w-xl text-4xl font-semibold tracking-tight text-balance'>
                {t('One calm control plane for models, quota, and access.')}
              </h2>
              <p className='text-muted-foreground max-w-xl text-sm leading-7'>
                {t(
                  'Use the same account surface to manage credentials, billing, notifications, and security without leaving the workflow.'
                )}
              </p>
            </div>
          </div>
          <div className='console-panel mx-auto w-full max-w-[460px] px-5 py-6 sm:px-7 sm:py-8'>
            {children}
          </div>
        </div>
      </div>
    </div>
  )
}
