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
import { useEffect, useState } from 'react'
import { Link } from '@tanstack/react-router'
import { ArrowRight, BookOpen } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { useStatus } from '@/hooks/use-status'
import { Button } from '@/components/ui/button'
import { CopyButton } from '@/components/copy-button'
import { HeroTerminalDemo } from '../hero-terminal-demo'

const HERO_ENDPOINTS = [
  '/v1/chat/completions',
  '/v1/responses',
  '/v1/messages',
  '/v1beta/models',
  '/v1/embeddings',
  '/v1/rerank',
  '/v1/images/generations',
  '/v1/images/edits',
  '/v1/images/variations',
  '/v1/audio/speech',
  '/v1/audio/transcriptions',
  '/v1/audio/translations',
]

const HERO_ENDPOINT_HEIGHT = 32
const HERO_ENDPOINT_INTERVAL = 2200
const HERO_ENDPOINT_TRANSITION = 450
const HERO_DEFAULT_ENDPOINT_INDEX = HERO_ENDPOINTS.indexOf('/v1/rerank')

interface HeroProps {
  className?: string
  isAuthenticated?: boolean
}

export function Hero(props: HeroProps) {
  const { t } = useTranslation()
  const { status } = useStatus()
  const [endpointIndex, setEndpointIndex] = useState(
    HERO_DEFAULT_ENDPOINT_INDEX
  )
  const [animateWheel, setAnimateWheel] = useState(true)
  const docsUrl =
    (status?.docs_link as string | undefined) || 'https://docs.newapi.pro'
  const baseUrl = typeof window === 'undefined' ? '' : window.location.origin
  const wheelEndpoints = HERO_ENDPOINTS.concat(HERO_ENDPOINTS)

  useEffect(() => {
    const intervalId = window.setInterval(() => {
      setEndpointIndex((current) => current + 1)
    }, HERO_ENDPOINT_INTERVAL)

    return () => window.clearInterval(intervalId)
  }, [])

  useEffect(() => {
    if (endpointIndex !== HERO_DEFAULT_ENDPOINT_INDEX + HERO_ENDPOINTS.length) {
      return
    }

    const timeoutId = window.setTimeout(() => {
      setAnimateWheel(false)
      setEndpointIndex(HERO_DEFAULT_ENDPOINT_INDEX)
      window.requestAnimationFrame(() => {
        window.requestAnimationFrame(() => {
          setAnimateWheel(true)
        })
      })
    }, HERO_ENDPOINT_TRANSITION)

    return () => window.clearTimeout(timeoutId)
  }, [endpointIndex])

  const renderDocsButton = () => {
    const isExternal = docsUrl.startsWith('http')
    if (isExternal) {
      return (
        <Button
          variant='outline'
          className='group border-border/50 hover:border-border hover:bg-muted/50 inline-flex h-11 items-center gap-1.5 rounded-lg px-5 text-sm font-medium'
          render={
            <a href={docsUrl} target='_blank' rel='noopener noreferrer' />
          }
        >
          <BookOpen className='text-muted-foreground/80 group-hover:text-foreground size-4 transition-colors duration-200' />
          <span>{t('Docs')}</span>
        </Button>
      )
    }
    return (
      <Button
        variant='outline'
        className='group border-border/50 hover:border-border hover:bg-muted/50 inline-flex h-11 items-center gap-1.5 rounded-lg px-5 text-sm font-medium'
        render={<Link to={docsUrl} />}
      >
        <BookOpen className='text-muted-foreground/80 group-hover:text-foreground size-4 transition-colors duration-200' />
        <span>{t('Docs')}</span>
      </Button>
    )
  }

  return (
    <section className='relative z-10 overflow-hidden px-6 pt-28 pb-6 md:pt-32 md:pb-8 lg:pt-36'>
      <div
        aria-hidden
        className='absolute inset-0 -z-10 bg-[linear-gradient(to_right,var(--border)_1px,transparent_1px),linear-gradient(to_bottom,var(--border)_1px,transparent_1px)] [mask-image:linear-gradient(180deg,black_0%,black_52%,transparent_100%)] bg-[size:5rem_5rem] opacity-[0.22]'
      />

      <div className='mx-auto grid max-w-6xl grid-cols-1 items-start gap-10 lg:grid-cols-[minmax(0,1.05fr)_minmax(440px,0.95fr)] lg:gap-10'>
        <div className='flex flex-col items-start text-left'>
          <div
            className='landing-animate-fade-up border-primary/15 bg-primary/5 text-primary mb-5 inline-flex items-center gap-1.5 rounded-full border px-3 py-1.5 text-[11px] font-semibold opacity-0'
            style={{ animationDelay: '0ms' }}
          >
            <span className='bg-primary relative inline-flex size-1.5 rounded-full' />
            <span>{t('Unified AI gateway')}</span>
          </div>

          <h1
            className='landing-animate-fade-up max-w-3xl text-[clamp(2.5rem,4.6vw,4.1rem)] leading-[1.05] font-semibold tracking-tight text-balance'
            style={{ animationDelay: '60ms' }}
          >
            {t('One stable control plane for every model your team uses.')}
          </h1>
          <p
            className='landing-animate-fade-up text-muted-foreground mt-5 max-w-2xl text-[15px] leading-7 opacity-0 md:text-base'
            style={{ animationDelay: '120ms' }}
          >
            {t(
              'Route traffic through a single base URL, manage keys and quota centrally, and keep billing, logs, and provider failover inside one operational surface.'
            )}
          </p>

          <div
            className='landing-animate-fade-up mt-8 w-full max-w-[35.75rem] rounded-[24px] border border-[rgba(28,31,35,0.08)] bg-white px-6 py-6 opacity-0 shadow-[0_10px_15px_-3px_rgba(0,0,0,0.10),0_4px_6px_-4px_rgba(0,0,0,0.10)]'
            style={{ animationDelay: '180ms' }}
          >
            <p className='text-sm font-normal tracking-[0.35px] text-[rgba(28,31,35,0.62)]'>
              {t('Replace the base URL to connect')}
            </p>
            <div className='mt-3 inline-flex h-10 w-full items-center rounded-[16px] border border-transparent bg-[rgba(46,50,56,0.05)]'>
              <span className='text-foreground min-w-0 flex-1 truncate pl-3 text-base leading-[38px] font-normal'>
                {baseUrl}
              </span>
              <div className='flex items-center gap-2 pr-1'>
                <div className='relative h-8 w-[9.5rem] overflow-hidden'>
                  <div
                    className={
                      animateWheel
                        ? 'absolute inset-x-0 top-0 transition-transform duration-450 ease-[cubic-bezier(0.22,1,0.36,1)]'
                        : 'absolute inset-x-0 top-0'
                    }
                    style={{
                      transform: `translateY(-${endpointIndex * HERO_ENDPOINT_HEIGHT}px)`,
                    }}
                  >
                    {wheelEndpoints.map((endpoint, index) => (
                      <div
                        key={`${endpoint}-${index}`}
                        className='text-primary flex h-8 items-center justify-center text-sm font-semibold'
                      >
                        {endpoint}
                      </div>
                    ))}
                  </div>
                </div>
                <CopyButton
                  value={baseUrl}
                  tooltip={t('Copy to clipboard')}
                  className='hover:bg-foreground/5 size-6 rounded-full bg-transparent p-0'
                  iconClassName='size-4 text-[rgba(28,31,35,0.62)]'
                />
              </div>
            </div>
          </div>

          <div
            className='landing-animate-fade-up mt-6 flex flex-wrap items-center gap-3 opacity-0'
            style={{ animationDelay: '240ms' }}
          >
            {props.isAuthenticated ? (
              <>
                <Button
                  className='group h-11 rounded-lg px-5 text-sm font-medium'
                  render={<Link to='/dashboard' />}
                >
                  {t('Go to Dashboard')}
                  <ArrowRight className='ml-1.5 size-4 transition-transform duration-200 group-hover:translate-x-0.5' />
                </Button>
                {renderDocsButton()}
              </>
            ) : (
              <>
                <Button
                  className='group h-11 rounded-lg px-5 text-sm font-medium'
                  render={<Link to='/sign-up' />}
                >
                  {t('Get Started')}
                  <ArrowRight className='ml-1.5 size-4 transition-transform duration-200 group-hover:translate-x-0.5' />
                </Button>
                <Button
                  variant='outline'
                  className='h-11 rounded-lg px-5 text-sm font-medium'
                  render={<Link to='/pricing' />}
                >
                  {t('View Pricing')}
                </Button>
                {renderDocsButton()}
              </>
            )}
          </div>
        </div>

        <div
          className='landing-animate-fade-up flex w-full justify-center opacity-0'
          style={{ animationDelay: '320ms' }}
        >
          <HeroTerminalDemo className='mt-4 lg:mt-0' />
        </div>
      </div>
    </section>
  )
}
