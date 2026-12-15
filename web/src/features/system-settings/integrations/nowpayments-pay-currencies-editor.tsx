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
import { Plus } from 'lucide-react'
import { type SetStateAction, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { StaticDataTable } from '@/components/data-table/static/static-data-table'
import { StaticRowActions } from '@/components/data-table/static/static-row-actions'
import { Dialog } from '@/components/dialog'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { PAYMENT_TYPES } from '@/features/wallet/constants'
import {
  getPaymentIcon,
  getPaymentIconImageSrc,
} from '@/features/wallet/lib/ui'

import { PaymentIconField } from './payment-icon-field'

/** A coin offered for NOWPayments; code is the NOWPayments ticker. */
export type NowPaymentsPayCurrency = {
  name: string
  code: string
  icon: string
}

// Mirrors the backend rules in setting.ParseNowPaymentsPayCurrencies.
const CURRENCY_CODE_PATTERN = /^[a-z0-9]{2,32}$/
const MAX_PAY_CURRENCIES = 50

const EMPTY_CURRENCY: NowPaymentsPayCurrency = { name: '', code: '', icon: '' }

type NowPaymentsPayCurrenciesEditorProps = {
  currencies: NowPaymentsPayCurrency[]
  onCurrenciesChange: (value: SetStateAction<NowPaymentsPayCurrency[]>) => void
}

export function NowPaymentsPayCurrenciesEditor(
  props: NowPaymentsPayCurrenciesEditorProps
) {
  const { t } = useTranslation()
  const [dialogOpen, setDialogOpen] = useState(false)
  const [editingIndex, setEditingIndex] = useState(-1)
  const [form, setForm] = useState<NowPaymentsPayCurrency>(EMPTY_CURRENCY)

  const openAdd = () => {
    setEditingIndex(-1)
    setForm(EMPTY_CURRENCY)
    setDialogOpen(true)
  }

  const openEdit = (index: number) => {
    setEditingIndex(index)
    setForm({ ...EMPTY_CURRENCY, ...props.currencies[index] })
    setDialogOpen(true)
  }

  const saveCurrency = () => {
    const currency = {
      name: form.name.trim(),
      code: form.code.trim().toLowerCase(),
      icon: form.icon,
    }
    if (!currency.name) {
      toast.error(t('Pay currency name is required'))
      return
    }
    if (!CURRENCY_CODE_PATTERN.test(currency.code)) {
      toast.error(
        t('Invalid pay currency code: {{code}}', { code: currency.code })
      )
      return
    }
    const duplicate = props.currencies.some(
      (item, index) => index !== editingIndex && item.code === currency.code
    )
    if (duplicate) {
      toast.error(
        t('Duplicate pay currency code: {{code}}', {
          code: currency.code,
        })
      )
      return
    }
    // The backend accepts only icons the wallet can show as an image.
    if (currency.icon && !getPaymentIconImageSrc(currency.icon)) {
      toast.error(
        t('Invalid pay currency icon: {{name}}', { name: currency.name })
      )
      return
    }
    if (editingIndex === -1 && props.currencies.length >= MAX_PAY_CURRENCIES) {
      toast.error(
        t('You can add up to {{max}} pay currencies', {
          max: MAX_PAY_CURRENCIES,
        })
      )
      return
    }
    if (editingIndex === -1) {
      props.onCurrenciesChange((previous) => [...previous, currency])
    } else {
      props.onCurrenciesChange((previous) =>
        previous.map((item, index) =>
          index === editingIndex ? currency : item
        )
      )
    }
    setDialogOpen(false)
  }

  return (
    <>
      <div className='space-y-3'>
        <div className='flex flex-wrap items-start justify-between gap-3'>
          <div className='min-w-0 space-y-1'>
            <h4 className='font-medium'>{t('Pay currencies')}</h4>
            <p className='text-muted-foreground text-sm'>
              {t(
                'Customers pick one of these coins in the wallet, and the invoice only accepts that coin. Leave empty to let customers choose on the NOWPayments page.'
              )}
            </p>
          </div>
          <Button type='button' variant='outline' size='sm' onClick={openAdd}>
            <Plus className='mr-1 h-3 w-3' aria-hidden='true' />
            {t('Add pay currency')}
          </Button>
        </div>

        <StaticDataTable
          data={props.currencies}
          emptyClassName='text-muted-foreground py-8'
          emptyContent={t('No pay currencies configured')}
          columns={[
            {
              id: 'name',
              header: t('Display name'),
              cell: (currency) => currency.name,
            },
            {
              id: 'icon',
              header: t('Icon'),
              cell: (currency) =>
                getPaymentIcon(
                  PAYMENT_TYPES.NOWPAYMENTS,
                  'h-6 w-6',
                  currency.icon,
                  currency.name,
                  currency.code
                ),
            },
            {
              id: 'code',
              header: t('Currency code'),
              cell: (currency) => (
                <code className='text-xs'>{currency.code}</code>
              ),
            },
            {
              id: 'actions',
              header: t('Actions'),
              className: 'text-right',
              cellClassName: 'text-right',
              cell: (_currency, index) => (
                <StaticRowActions
                  editLabel={t('Edit')}
                  deleteLabel={t('Delete')}
                  menuLabel={t('Open menu')}
                  onEdit={() => openEdit(index)}
                  onDelete={() =>
                    props.onCurrenciesChange((previous) =>
                      previous.filter((_, i) => i !== index)
                    )
                  }
                />
              ),
            },
          ]}
        />
      </div>

      <Dialog
        open={dialogOpen}
        onOpenChange={setDialogOpen}
        title={
          editingIndex === -1 ? t('Add pay currency') : t('Edit pay currency')
        }
        contentHeight='auto'
        bodyClassName='space-y-4'
        footer={
          <>
            <Button
              type='button'
              variant='outline'
              onClick={() => setDialogOpen(false)}
            >
              {t('Cancel')}
            </Button>
            <Button type='button' onClick={saveCurrency}>
              {t('Confirm')}
            </Button>
          </>
        }
      >
        <div className='space-y-3'>
          <div className='grid gap-1.5'>
            <Label htmlFor='nowpayments-pay-currency-name' required>
              {t('Display name')}
            </Label>
            <Input
              id='nowpayments-pay-currency-name'
              placeholder='USDT (BEP-20)'
              value={form.name}
              onChange={(event) =>
                setForm((previous) => ({
                  ...previous,
                  name: event.target.value,
                }))
              }
            />
          </div>
          <div className='grid gap-1.5'>
            <Label htmlFor='nowpayments-pay-currency-code' required>
              {t('Currency code')}
            </Label>
            <Input
              id='nowpayments-pay-currency-code'
              placeholder='usdtbsc'
              value={form.code}
              onChange={(event) =>
                setForm((previous) => ({
                  ...previous,
                  code: event.target.value,
                }))
              }
            />
            <p className='text-muted-foreground text-xs'>
              {t(
                'NOWPayments ticker, such as usdtbsc or usdttrc20. Enable the coin in your NOWPayments account first.'
              )}
            </p>
          </div>
          <div className='grid gap-1.5'>
            <PaymentIconField
              value={form.icon}
              alt={form.name || t('Icon')}
              onChange={(icon) =>
                setForm((previous) => ({ ...previous, icon }))
              }
            />
            <p className='text-muted-foreground text-xs'>
              {t(
                'Leave the icon empty to use the built-in coin logo with its chain badge for common coins such as usdtbsc and usdttrc20.'
              )}
            </p>
          </div>
        </div>
      </Dialog>
    </>
  )
}
