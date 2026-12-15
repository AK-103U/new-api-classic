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
import i18next from 'i18next'
import { Bitcoin, CreditCard, Landmark } from 'lucide-react'
import type { ReactNode } from 'react'

import { IconAlipay, IconWeChat, IconStripe } from '@/assets/brand-icons'
import { ReactIconByName } from '@/components/react-icon-by-name'
import { cn } from '@/lib/utils'

import { PAYMENT_TYPES, PAYMENT_ICON_COLORS } from '../constants'
import { getNowPaymentsCurrencyIcon } from './crypto-icons'

// ============================================================================
// UI Helper Functions
// ============================================================================

/**
 * Resolves a backend-provided image URL to https only. Rejects http:,
 * data:, blob:, file:, relative paths, and URLs with userinfo, which are unsafe
 * or ambiguous in <img src/>.
 */
function normalizeHttpIconUrl(raw: string | undefined | null): string | null {
  if (!raw) return null
  const s = raw.trim()
  if (!s) return null
  if (!/^https:\/\//i.test(s)) return null

  let url: URL
  try {
    url = new URL(s)
  } catch {
    return null
  }
  if (url.protocol !== 'https:') {
    return null
  }
  if (url.username || url.password) {
    return null
  }
  return url.toString()
}

/**
 * Admin upload fields (Waffo pay methods, NOWPayments coins) store the icon as
 * a base64 data URL. Only the image types those fields accept are rendered;
 * any other data: URL is rejected.
 */
const UPLOADED_ICON_DATA_URL =
  /^data:image\/(?:png|jpeg|webp|svg\+xml);base64,[A-Za-z0-9+/]+=*$/

/**
 * Returns the configured icon when it renders as an image: a safe https URL
 * or an uploaded image with data. Anything else returns null.
 */
export function getPaymentIconImageSrc(
  icon: string | undefined
): string | null {
  const iconValue = icon?.trim()
  if (!iconValue) return null
  return (
    normalizeHttpIconUrl(iconValue) ??
    (UPLOADED_ICON_DATA_URL.test(iconValue) ? iconValue : null)
  )
}

/**
 * Get payment method icon component
 *
 * When icon is provided, render a safe https or uploaded image, or resolve it
 * as a react-icons component name. Invalid configured icons intentionally
 * render nothing instead of falling back to the payment type. Without one, a
 * NOWPayments coin with a built-in logo shows that logo with its chain badge.
 */
export function getPaymentIcon(
  paymentType: string | undefined,
  className: string = 'h-4 w-4',
  icon?: string,
  altName?: string,
  payCurrency?: string
): ReactNode {
  const iconValue = icon?.trim()
  const safeIconUrl = getPaymentIconImageSrc(iconValue)
  if (safeIconUrl) {
    return (
      <img
        src={safeIconUrl}
        alt={altName || paymentType || 'payment'}
        className={className}
        style={{ objectFit: 'contain' }}
        loading='lazy'
        decoding='async'
        referrerPolicy='no-referrer'
      />
    )
  }
  if (iconValue) {
    return (
      <ReactIconByName
        name={iconValue}
        className={className}
        title={altName || paymentType || iconValue}
      />
    )
  }

  const coinIcon =
    paymentType === PAYMENT_TYPES.NOWPAYMENTS
      ? getNowPaymentsCurrencyIcon(payCurrency)
      : null
  if (coinIcon) {
    return (
      <span className={cn('relative inline-flex shrink-0', className)}>
        <img
          src={coinIcon.token}
          alt={altName || payCurrency}
          className='h-full w-full rounded-full'
        />
        {coinIcon.network && (
          <img
            src={coinIcon.network}
            alt=''
            aria-hidden='true'
            className='ring-background absolute -right-[15%] -bottom-[15%] h-1/2 w-1/2 rounded-full ring-2'
          />
        )}
      </span>
    )
  }

  if (!paymentType) {
    return <CreditCard className={className} />
  }

  switch (paymentType) {
    case PAYMENT_TYPES.ALIPAY:
      return (
        <IconAlipay
          className={className}
          style={{ color: PAYMENT_ICON_COLORS[PAYMENT_TYPES.ALIPAY] }}
        />
      )
    case PAYMENT_TYPES.WECHAT:
      return (
        <IconWeChat
          className={className}
          style={{ color: PAYMENT_ICON_COLORS[PAYMENT_TYPES.WECHAT] }}
        />
      )
    case PAYMENT_TYPES.STRIPE:
      return (
        <IconStripe
          className={className}
          style={{ color: PAYMENT_ICON_COLORS[PAYMENT_TYPES.STRIPE] }}
        />
      )
    case PAYMENT_TYPES.CREEM:
      return (
        <Landmark
          className={className}
          style={{ color: PAYMENT_ICON_COLORS[PAYMENT_TYPES.CREEM] }}
        />
      )
    case PAYMENT_TYPES.WAFFO:
      return (
        <CreditCard
          className={className}
          style={{ color: PAYMENT_ICON_COLORS[PAYMENT_TYPES.WAFFO] }}
        />
      )
    case PAYMENT_TYPES.WAFFO_PANCAKE:
      // The W glyph fills only ~40% of its viewBox vertically (wide and
      // short letterform); scale(2) brings its rendered height in line
      // with Stripe's S and Creem's Landmark.
      return (
        <span
          className={`inline-flex items-center justify-center leading-none ${className}`}
          style={{ transform: 'scale(2)' }}
        >
          <img
            src='/waffo-logo-light.svg'
            alt={i18next.t('Waffo')}
            className='block h-full w-full object-contain dark:hidden'
          />
          <img
            src='/waffo-logo-dark.svg'
            alt={i18next.t('Waffo')}
            className='hidden h-full w-full object-contain dark:block'
          />
        </span>
      )
    case PAYMENT_TYPES.NOWPAYMENTS:
      return (
        <Bitcoin
          className={className}
          style={{ color: PAYMENT_ICON_COLORS[PAYMENT_TYPES.NOWPAYMENTS] }}
        />
      )
    default:
      return <CreditCard className={className} />
  }
}
