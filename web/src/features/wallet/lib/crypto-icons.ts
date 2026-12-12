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
import bscNetwork from '@/assets/crypto-icons/networks/bsc.svg'
import ethereumNetwork from '@/assets/crypto-icons/networks/ethereum.svg'
import polygonNetwork from '@/assets/crypto-icons/networks/polygon.svg'
import solanaNetwork from '@/assets/crypto-icons/networks/solana.svg'
import tronNetwork from '@/assets/crypto-icons/networks/tron.svg'
import bnbToken from '@/assets/crypto-icons/tokens/bnb.svg'
import btcToken from '@/assets/crypto-icons/tokens/btc.svg'
import daiToken from '@/assets/crypto-icons/tokens/dai.svg'
import ethToken from '@/assets/crypto-icons/tokens/eth.svg'
import ltcToken from '@/assets/crypto-icons/tokens/ltc.svg'
import polToken from '@/assets/crypto-icons/tokens/pol.svg'
import solToken from '@/assets/crypto-icons/tokens/sol.svg'
import tonToken from '@/assets/crypto-icons/tokens/ton.svg'
import trxToken from '@/assets/crypto-icons/tokens/trx.svg'
import usdcToken from '@/assets/crypto-icons/tokens/usdc.svg'
import usdtToken from '@/assets/crypto-icons/tokens/usdt.svg'

/** A coin logo, plus the logo of the chain it travels on when that differs. */
export type CryptoCurrencyIcon = {
  token: string
  network?: string
}

/**
 * Built-in icons for NOWPayments tickers. Every ticker and chain here was
 * checked against the NOWPayments currency list (its ticker and network
 * fields); coins native to their own chain carry no network badge.
 */
const NOWPAYMENTS_CURRENCY_ICONS = new Map<string, CryptoCurrencyIcon>([
  ['btc', { token: btcToken }],
  ['eth', { token: ethToken }],
  ['bnbbsc', { token: bnbToken }],
  ['trx', { token: trxToken }],
  ['sol', { token: solToken }],
  ['ton', { token: tonToken }],
  ['ltc', { token: ltcToken }],
  ['maticmainnet', { token: polToken }],
  ['matic', { token: polToken, network: ethereumNetwork }],
  ['ethbsc', { token: ethToken, network: bscNetwork }],
  ['dai', { token: daiToken, network: ethereumNetwork }],
  ['usdc', { token: usdcToken, network: ethereumNetwork }],
  ['usdcmatic', { token: usdcToken, network: polygonNetwork }],
  ['usdtbsc', { token: usdtToken, network: bscNetwork }],
  ['usdttrc20', { token: usdtToken, network: tronNetwork }],
  ['usdterc20', { token: usdtToken, network: ethereumNetwork }],
  ['usdtsol', { token: usdtToken, network: solanaNetwork }],
])

export function getNowPaymentsCurrencyIcon(
  code: string | undefined
): CryptoCurrencyIcon | null {
  if (!code) return null
  return NOWPAYMENTS_CURRENCY_ICONS.get(code.trim().toLowerCase()) ?? null
}
