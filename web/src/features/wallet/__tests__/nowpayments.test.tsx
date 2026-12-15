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
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, expect, it, vi } from 'vitest'

import tronNetworkLogo from '@/assets/crypto-icons/networks/tron.svg'
import usdtLogo from '@/assets/crypto-icons/tokens/usdt.svg'
import { api } from '@/lib/api'
import { ROLE } from '@/lib/roles'
import { useAuthStore } from '@/stores/auth-store'

import { Wallet } from '..'
import { BillingHistoryDialog } from '../components/dialogs/billing-history-dialog'

afterEach(() => vi.restoreAllMocks())

function renderWallet(topupInfoOverrides: Record<string, unknown> = {}) {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  vi.spyOn(api, 'get').mockImplementation(async (url) => {
    let data: unknown = {}
    if (url === '/api/status') data = { price: 7.3 }
    if (url === '/api/subscription/plans') data = []
    if (url === '/api/user/topup/info') {
      data = {
        enable_nowpayments_topup: true,
        nowpayments_unit_price: 1,
        nowpayments_price_currency: 'USD',
        nowpayments_min_topup: 10,
        amount_options: [10],
        pay_methods: [{ name: 'NOWPayments', type: 'nowpayments' }],
        ...topupInfoOverrides,
      }
    }
    return { data: { success: true, data } }
  })
  render(
    <QueryClientProvider client={client}>
      <Wallet />
    </QueryClientProvider>
  )
  return userEvent.setup()
}

it('quotes USD presets and confirmation using NOWPayments instead of the global price', async () => {
  vi.spyOn(api, 'post').mockResolvedValue({
    data: { message: 'success', data: '10.00' },
  })
  const user = renderWallet()
  expect(await screen.findByRole('button', { name: /^10 / })).toHaveTextContent(
    'Pay 10 USD'
  )
  await user.click(screen.getByRole('button', { name: 'NOWPayments' }))
  expect(await screen.findByRole('alertdialog')).toHaveTextContent('10 USD')
})

it('does not open payment confirmation when the gateway rejects the quote', async () => {
  const post = vi.spyOn(api, 'post').mockResolvedValue({
    data: { message: 'error', data: 'Payment amount is too low' },
  })
  const user = renderWallet()
  const button = await screen.findByRole('button', { name: 'NOWPayments' })
  await waitFor(() => expect(post).toHaveBeenCalled())
  post.mockClear()
  await user.click(button)
  expect(post).toHaveBeenCalledWith(
    '/api/user/nowpayments/amount',
    { amount: 10 },
    expect.anything()
  )
  expect(screen.queryByRole('alertdialog')).not.toBeInTheDocument()
})

it('shows each coin button with its built-in coin logo and chain badge at the larger size', async () => {
  renderWallet({
    nowpayments_pay_currencies: [
      { name: 'USDT (TRC-20)', code: 'usdttrc20', icon: '' },
    ],
  })

  const button = await screen.findByRole('button', { name: 'USDT (TRC-20)' })
  const coinLogo = within(button).getByRole('img', { name: 'USDT (TRC-20)' })
  expect(coinLogo).toHaveAttribute('src', usdtLogo)
  expect(coinLogo.parentElement).toHaveClass('h-6', 'w-6')
  expect(button.querySelector('img[aria-hidden="true"]')).toHaveAttribute(
    'src',
    tronNetworkLogo
  )
})

it('orders a NOWPayments invoice locked to the coin picked in the wallet', async () => {
  const post = vi
    .spyOn(api, 'post')
    .mockImplementation(async (url) =>
      url === '/api/user/nowpayments/pay'
        ? { data: { message: 'error', data: 'Failed to start payment' } }
        : { data: { message: 'success', data: '10.00' } }
    )
  const user = renderWallet({
    nowpayments_pay_currencies: [
      { name: 'USDT (BEP-20)', code: 'usdtbsc', icon: '' },
      { name: 'USDT (TRC-20)', code: 'usdttrc20', icon: '' },
    ],
  })

  expect(
    await screen.findByRole('button', { name: 'USDT (TRC-20)' })
  ).toBeInTheDocument()
  expect(
    screen.queryByRole('button', { name: 'NOWPayments' })
  ).not.toBeInTheDocument()

  await user.click(screen.getByRole('button', { name: 'USDT (BEP-20)' }))
  const dialog = await screen.findByRole('alertdialog')
  expect(dialog).toHaveTextContent('USDT (BEP-20)')
  await user.click(
    within(dialog).getByRole('button', { name: 'Confirm Payment' })
  )

  await waitFor(() =>
    expect(post).toHaveBeenCalledWith(
      '/api/user/nowpayments/pay',
      { amount: 10, pay_currency: 'usdtbsc' },
      expect.anything()
    )
  )
})

it('lets an administrator complete a NOWPayments order the wallet expired, but not an expired order from another gateway', async () => {
  const originalAuth = useAuthStore.getState().auth
  useAuthStore.setState({
    auth: {
      ...originalAuth,
      user: { id: 1, username: 'root', role: ROLE.SUPER_ADMIN },
    },
  })
  try {
    const order = (
      trade_no: string,
      status: string,
      payment_method: string
    ) => ({
      id: trade_no,
      user_id: 2,
      trade_no,
      status,
      payment_method,
      amount: 10,
      money: 10,
      create_time: 1,
    })
    vi.spyOn(api, 'get').mockResolvedValue({
      data: {
        success: true,
        data: {
          total: 3,
          items: [
            order('NOWPAY-EXPIRED', 'expired', 'nowpayments'),
            order('STRIPE-EXPIRED', 'expired', 'stripe'),
            order('NOWPAY-PAID', 'success', 'nowpayments'),
          ],
        },
      },
    })
    const post = vi
      .spyOn(api, 'post')
      .mockResolvedValue({ data: { success: true } })
    render(<BillingHistoryDialog open onOpenChange={vi.fn()} />)
    await screen.findByText('STRIPE-EXPIRED')

    const completeButtons = screen.getAllByRole('button', {
      name: 'Complete Order',
    })
    expect(completeButtons).toHaveLength(1)
    const user = userEvent.setup()
    await user.click(completeButtons[0])
    await user.click(
      within(await screen.findByRole('alertdialog')).getByRole('button', {
        name: 'Confirm',
      })
    )
    await waitFor(() =>
      expect(post).toHaveBeenCalledWith('/api/user/topup/complete', {
        trade_no: 'NOWPAY-EXPIRED',
      })
    )
  } finally {
    useAuthStore.setState({ auth: originalAuth })
  }
})
