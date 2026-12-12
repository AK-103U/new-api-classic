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
import { useState, type ComponentProps } from 'react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { api } from '@/lib/api'

import { SettingsPageProvider } from '../../components/settings-page-context'
import { PaymentSettingsSection } from '../payment-settings-section'

type PaymentValues = ComponentProps<
  typeof PaymentSettingsSection
>['defaultValues']

const defaults: PaymentValues = {
  PayAddress: '',
  EpayId: '',
  EpayKey: '',
  EpaySignType: 'MD5',
  EpayMerchantPrivateKey: '',
  EpayPlatformPublicKey: '',
  Price: 7.3,
  MinTopUp: 1,
  CustomCallbackAddress: '',
  PayMethods: '[]',
  AmountOptions: '[]',
  AmountDiscount: '{}',
  StripeApiSecret: '',
  StripeWebhookSecret: '',
  StripePriceId: '',
  StripeUnitPrice: 8,
  StripeMinTopUp: 1,
  StripePromotionCodesEnabled: false,
  CreemApiKey: '',
  CreemWebhookSecret: '',
  CreemTestMode: false,
  CreemProducts: '[]',
  NowPaymentsEnabled: true,
  NowPaymentsApiKey: '',
  NowPaymentsIpnSecret: '',
  NowPaymentsSandbox: false,
  NowPaymentsPriceCurrency: 'usd',
  NowPaymentsUnitPrice: 1,
  NowPaymentsMinTopUp: 1,
  NowPaymentsReturnUrl: '',
  NowPaymentsPayCurrencies: '[]',
}

function PaymentFixture() {
  const [actions, setActions] = useState<HTMLDivElement | null>(null)
  return (
    <SettingsPageProvider actionsContainer={actions}>
      <div ref={setActions} />
      <PaymentSettingsSection
        defaultValues={defaults}
        waffoDefaultValues={{
          WaffoEnabled: false,
          WaffoApiKey: '',
          WaffoPrivateKey: '',
          WaffoPublicCert: '',
          WaffoSandboxPublicCert: '',
          WaffoSandboxApiKey: '',
          WaffoSandboxPrivateKey: '',
          WaffoSandbox: false,
          WaffoMerchantId: '',
          WaffoCurrency: 'USD',
          WaffoUnitPrice: 1,
          WaffoMinTopUp: 1,
          WaffoNotifyUrl: '',
          WaffoReturnUrl: '',
          WaffoPayMethods: '[]',
        }}
        waffoPancakeDefaultValues={{
          WaffoPancakeMerchantID: '',
          WaffoPancakePrivateKey: '',
          WaffoPancakeReturnURL: '',
        }}
        complianceDefaults={{
          confirmed: true,
          termsVersion: 'v1',
          confirmedAt: 1,
          confirmedBy: 1,
        }}
      />
    </SettingsPageProvider>
  )
}

async function openNowPaymentsTab() {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  render(
    <QueryClientProvider client={client}>
      <PaymentFixture />
    </QueryClientProvider>
  )
  const user = userEvent.setup()
  await user.click(screen.getByRole('tab', { name: 'NOWPayments' }))
  return user
}

afterEach(() => vi.restoreAllMocks())

describe('NOWPayments settings', () => {
  it('can pause new orders without changing the saved gateway settings', async () => {
    const request = vi
      .spyOn(api, 'put')
      .mockResolvedValue({ data: { success: true } })
    const user = await openNowPaymentsTab()
    await user.click(screen.getByRole('switch', { name: 'Enable NOWPayments' }))
    await user.click(screen.getByRole('button', { name: 'Save all settings' }))
    await waitFor(() =>
      expect(request).toHaveBeenCalledWith('/api/option/', {
        key: 'NowPaymentsEnabled',
        value: false,
      })
    )
    expect(request).toHaveBeenCalledTimes(1)
  })

  it('saves trimmed credentials, sandbox mode and a lowercase price currency', async () => {
    const request = vi
      .spyOn(api, 'put')
      .mockResolvedValue({ data: { success: true } })
    const user = await openNowPaymentsTab()

    await user.type(
      screen.getByPlaceholderText('Enter NOWPayments API key'),
      ' sandbox-api-key '
    )
    await user.type(
      screen.getByPlaceholderText('Enter IPN secret'),
      ' sandbox-ipn-secret '
    )
    await user.click(screen.getByRole('switch', { name: 'Sandbox mode' }))
    const currency = screen.getByRole('textbox', { name: 'Currency' })
    await user.clear(currency)
    await user.type(currency, 'EUR')
    await user.click(screen.getByRole('button', { name: 'Save all settings' }))

    await waitFor(() => expect(request).toHaveBeenCalledTimes(4))
    expect(request.mock.calls.map((call) => call[1])).toEqual([
      { key: 'NowPaymentsApiKey', value: 'sandbox-api-key' },
      { key: 'NowPaymentsIpnSecret', value: 'sandbox-ipn-secret' },
      { key: 'NowPaymentsSandbox', value: true },
      { key: 'NowPaymentsPriceCurrency', value: 'eur' },
    ])
  })

  it('keeps the saved API key and IPN secret when their fields stay blank', async () => {
    const request = vi
      .spyOn(api, 'put')
      .mockResolvedValue({ data: { success: true } })
    const user = await openNowPaymentsTab()

    await user.click(screen.getByRole('switch', { name: 'Sandbox mode' }))
    await user.click(screen.getByRole('button', { name: 'Save all settings' }))

    await waitFor(() =>
      expect(request).toHaveBeenCalledWith('/api/option/', {
        key: 'NowPaymentsSandbox',
        value: true,
      })
    )
    expect(request).toHaveBeenCalledTimes(1)
  })

  it('saves an added pay currency with its ticker trimmed and lowercased', async () => {
    const request = vi
      .spyOn(api, 'put')
      .mockResolvedValue({ data: { success: true } })
    const user = await openNowPaymentsTab()

    await user.click(screen.getByRole('button', { name: 'Add pay currency' }))
    const dialog = await screen.findByRole('dialog')
    await user.type(
      within(dialog).getByLabelText(/Display name/),
      'USDT (BEP-20)'
    )
    await user.type(within(dialog).getByLabelText(/Currency code/), ' USDTBSC ')
    await user.click(within(dialog).getByRole('button', { name: 'Confirm' }))
    await waitFor(() =>
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    )
    expect(screen.getByText('usdtbsc')).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'Save all settings' }))
    await waitFor(() =>
      expect(request).toHaveBeenCalledWith('/api/option/', {
        key: 'NowPaymentsPayCurrencies',
        value: JSON.stringify([
          { name: 'USDT (BEP-20)', code: 'usdtbsc', icon: '' },
        ]),
      })
    )
    expect(request).toHaveBeenCalledTimes(1)
  })

  it('keeps the dialog open and the list empty when the ticker is not a NOWPayments code', async () => {
    const user = await openNowPaymentsTab()

    await user.click(screen.getByRole('button', { name: 'Add pay currency' }))
    const dialog = await screen.findByRole('dialog')
    await user.type(within(dialog).getByLabelText(/Display name/), 'USDT')
    await user.type(within(dialog).getByLabelText(/Currency code/), 'usdt-bsc')
    await user.click(within(dialog).getByRole('button', { name: 'Confirm' }))

    expect(screen.getByRole('dialog')).toBeInTheDocument()
    expect(screen.getByText('No pay currencies configured')).toBeInTheDocument()
  })
})
