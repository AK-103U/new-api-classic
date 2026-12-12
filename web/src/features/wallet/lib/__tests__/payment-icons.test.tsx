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
import { render, screen } from '@testing-library/react'
import { expect, test } from 'vitest'

import btcLogo from '@/assets/crypto-icons/tokens/btc.svg'

import { PAYMENT_ICON_COLORS, PAYMENT_TYPES } from '../../constants'
import { getPaymentIcon } from '../ui'

test.each([
  [PAYMENT_TYPES.ALIPAY, 'Alipay'],
  [PAYMENT_TYPES.WECHAT, 'WeChat'],
  [PAYMENT_TYPES.STRIPE, 'Stripe'],
])(
  'the built-in %s icon preserves the requested size and payment color',
  (type, label) => {
    render(getPaymentIcon(type, 'h-6 w-6'))
    const icon = screen.getByRole('img', { name: label })
    expect(icon).toHaveClass('h-6', 'w-6')
    expect(icon).toHaveStyle({ color: PAYMENT_ICON_COLORS[type] })
  }
)

test('an admin-configured Simple Icon still resolves through the lazy icon loader', async () => {
  render(
    getPaymentIcon(
      PAYMENT_TYPES.ALIPAY,
      'h-4 w-4',
      'SiAlipay',
      'Configured Alipay'
    )
  )
  const title = await screen.findByTitle('Configured Alipay')
  expect(title.closest('svg')).toHaveClass('h-4', 'w-4')
})

test('an uploaded coin icon stored as an image data URL renders as that image', () => {
  const icon = 'data:image/png;base64,iVBORw0KGgo='
  render(getPaymentIcon(PAYMENT_TYPES.NOWPAYMENTS, 'h-4 w-4', icon, 'USDT'))
  expect(screen.getByRole('img', { name: 'USDT' })).toHaveAttribute('src', icon)
})

test('a data URL that is not an uploaded image type is never used as an image source', () => {
  const { container } = render(
    getPaymentIcon(
      PAYMENT_TYPES.NOWPAYMENTS,
      'h-4 w-4',
      'data:text/html;base64,PHNjcmlwdD4=',
      'USDT'
    )
  )
  expect(container.querySelector('img')).toBeNull()
})

test('a native NOWPayments coin shows its built-in logo without a chain badge', () => {
  const { container } = render(
    getPaymentIcon(PAYMENT_TYPES.NOWPAYMENTS, 'h-6 w-6', '', 'Bitcoin', 'btc')
  )
  expect(screen.getByRole('img', { name: 'Bitcoin' })).toHaveAttribute(
    'src',
    btcLogo
  )
  expect(container.querySelectorAll('img')).toHaveLength(1)
})

test('an admin-uploaded coin icon replaces the built-in logo and chain badge', () => {
  const icon = 'data:image/png;base64,iVBORw0KGgo='
  const { container } = render(
    getPaymentIcon(
      PAYMENT_TYPES.NOWPAYMENTS,
      'h-6 w-6',
      icon,
      'USDT (BEP-20)',
      'usdtbsc'
    )
  )
  expect(screen.getByRole('img', { name: 'USDT (BEP-20)' })).toHaveAttribute(
    'src',
    icon
  )
  expect(container.querySelectorAll('img')).toHaveLength(1)
})

test.each(['xmr', 'constructor'])(
  'a coin code without a built-in logo (%s) falls back to the NOWPayments icon',
  (code) => {
    const { container } = render(
      getPaymentIcon(PAYMENT_TYPES.NOWPAYMENTS, 'h-6 w-6', '', 'Coin', code)
    )
    expect(container.querySelector('img')).toBeNull()
    expect(container.querySelector('svg')).toHaveClass('h-6', 'w-6')
  }
)
