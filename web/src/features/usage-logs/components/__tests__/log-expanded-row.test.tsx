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
import {
  createMemoryHistory,
  createRootRoute,
  createRoute,
  createRouter,
  RouterProvider,
} from '@tanstack/react-router'
import { cleanup, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { createInstance } from 'i18next'
import { I18nextProvider } from 'react-i18next'
import { afterEach, expect, test, vi } from 'vitest'

import fr from '@/i18n/locales/fr.json'
import ru from '@/i18n/locales/ru.json'
import viLocale from '@/i18n/locales/vi.json'
import zh from '@/i18n/locales/zh.json'
import { api } from '@/lib/api'
import { ROLE } from '@/lib/roles'
import { useAuthStore } from '@/stores/auth-store'
import { useSystemConfigStore } from '@/stores/system-config-store'

import { usageLogSchema } from '../../data/schema'
import { LogExpandedRow } from '../log-expanded-row'
import { UsageLogsProvider } from '../usage-logs-provider'
import { UsageLogsTable } from '../usage-logs-table'

const sampleLog = usageLogSchema.parse({
  id: 1,
  user_id: 1,
  created_at: 1788840000,
  type: 2,
  content: '',
  username: 'tester',
  token_name: 'token',
  model_name: 'gpt-5',
  quota: 5000,
  prompt_tokens: 1000,
  completion_tokens: 200,
  use_time: 2,
  is_stream: true,
  channel: 8,
  channel_name: 'example-channel',
  request_id: 'req-123456',
  upstream_request_id: 'upstream-req-123456',
  ip: '203.0.113.42',
  other: JSON.stringify({
    model_ratio: 1,
    completion_ratio: 2,
    group_ratio: 1,
  }),
})

afterEach(() => {
  cleanup()
  useAuthStore.setState(useAuthStore.getInitialState(), true)
  useSystemConfigStore.setState(useSystemConfigStore.getInitialState(), true)
  localStorage.clear()
})

test.each([
  { lng: 'ru', locale: ru, expectedLabel: 'Информация о канале:' },
  { lng: 'fr', locale: fr, expectedLabel: 'Informations du canal:' },
  { lng: 'vi', locale: viLocale, expectedLabel: 'Thông tin kênh:' },
  { lng: 'zh', locale: zh, expectedLabel: '渠道信息:' },
])(
  'renders expanded row labels without fixed w-24 or nowrap clipping ($lng)',
  async ({ lng, locale, expectedLabel }) => {
    const i18n = createInstance()
    await i18n.init({
      lng,
      fallbackLng: false,
      resources: { [lng]: locale },
      nsSeparator: false,
      interpolation: { escapeValue: false },
    })

    render(
      <I18nextProvider i18n={i18n}>
        <LogExpandedRow log={sampleLog} isAdmin />
      </I18nextProvider>
    )

    const label = screen.getByText(expectedLabel)
    const value = screen.getByText('#8 - example-channel')
    const item = label.parentElement
    const root = item?.parentElement?.parentElement

    expect(label).not.toHaveClass('w-24')
    expect(label).toHaveClass(
      'min-w-24',
      'max-w-[45%]',
      'shrink-0',
      'wrap-anywhere'
    )
    expect(value).toHaveClass('min-w-0', 'flex-1')
    expect(item).toHaveClass('min-w-0')
    expect(root).toHaveClass('whitespace-normal')
  }
)

test('keeps expanded row table cell wrappable when opening a common log row in Russian', async () => {
  const user = userEvent.setup()
  const i18n = createInstance()
  await i18n.init({
    lng: 'ru',
    fallbackLng: false,
    resources: { ru },
    nsSeparator: false,
    interpolation: { escapeValue: false },
  })

  useAuthStore
    .getState()
    .auth.setUser({ id: 1, username: 'tester', role: ROLE.ADMIN })

  vi.spyOn(api, 'get').mockImplementation(async (url) => {
    let data: unknown = { quota: 0, rpm: 0, tpm: 0 }
    if (url === '/api/subscription/admin/plans') {
      data = []
    } else if (
      url.startsWith('/api/log?') ||
      url.startsWith('/api/log/self?')
    ) {
      data = { items: [sampleLog], total: 1 }
    } else if (url === '/api/group/') {
      data = []
    } else if (url === '/api/user/self/groups') {
      data = {}
    }
    return { data: { success: true, data } }
  })

  const root = createRootRoute()
  const auth = createRoute({ getParentRoute: () => root, id: '_authenticated' })
  const logs = createRoute({
    getParentRoute: () => auth,
    path: '/usage-logs/$section',
    component: () => <UsageLogsTable logCategory='common' />,
    validateSearch: (search: Record<string, unknown>) => search,
  })
  const router = createRouter({
    routeTree: root.addChildren([auth.addChildren([logs])]),
    history: createMemoryHistory({ initialEntries: ['/usage-logs/common'] }),
  })
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })

  render(
    <I18nextProvider i18n={i18n}>
      <QueryClientProvider client={client}>
        <UsageLogsProvider>
          <RouterProvider router={router} />
        </UsageLogsProvider>
      </QueryClientProvider>
    </I18nextProvider>
  )

  const rowCell = await screen.findByText('gpt-5')
  await waitFor(() => expect(client.isFetching()).toBe(0))

  const row = rowCell.closest('tr')
  expect(row).not.toBeNull()
  await user.click(row as HTMLElement)

  const channelLabel = await screen.findByText('Информация о канале:')
  const channelValue = screen.getByText('#8 - example-channel')
  const expandedCell = channelLabel.closest('td[data-slot="table-cell"]')

  expect(expandedCell).not.toBeNull()
  expect(expandedCell).toHaveClass('whitespace-normal')
  expect(expandedCell).not.toHaveClass('whitespace-nowrap')
  expect(channelLabel).toHaveClass('min-w-24', 'max-w-[45%]', 'wrap-anywhere')
  expect(channelValue).toHaveClass('min-w-0', 'flex-1')
})
