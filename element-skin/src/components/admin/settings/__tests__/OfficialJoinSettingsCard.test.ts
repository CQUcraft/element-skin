import { createApp, h, nextTick } from 'vue'
import ElementPlus from 'element-plus'
import { describe, expect, it } from 'vitest'

import type { OfficialJoinPolicyInput } from '@/api/types'
import OfficialJoinSettingsCard from '../OfficialJoinSettingsCard.vue'

function mountCard(props: Record<string, unknown>) {
  const host = document.createElement('div')
  document.body.appendChild(host)
  const app = createApp({
    render: () => h(OfficialJoinSettingsCard, props),
  })
  app.use(ElementPlus)
  app.mount(host)
  return {
    host,
    unmount() {
      app.unmount()
      host.remove()
    },
  }
}

function findButton(container: HTMLElement, label: string): HTMLButtonElement {
  const button = Array.from(container.querySelectorAll('button')).find((item) =>
    item.textContent?.includes(label),
  )
  if (!button) {
    throw new Error(`button not found: ${label}`)
  }
  return button
}

describe('OfficialJoinSettingsCard', () => {
  it('shows warning when Microsoft provider is missing and emits intents', async () => {
    let saved = 0
    let managedProviders = 0
    let refreshedKeys = 0
    const updates: OfficialJoinPolicyInput[] = []

    const mounted = mountCard({
      modelValue: {
        enabled: true,
        require_enabled_provider: false,
      },
      status: {
        enabled: true,
        require_enabled_provider: false,
        updated_at: 100,
        has_enabled_microsoft_provider: false,
        public_keys_ready: false,
      },
      dirty: true,
      saving: false,
      refreshingKeys: false,
      'onUpdate:modelValue': (value: OfficialJoinPolicyInput) => updates.push(value),
      onSave: () => {
        saved += 1
      },
      onManageProviders: () => {
        managedProviders += 1
      },
      onRefreshKeys: () => {
        refreshedKeys += 1
      },
    })
    await nextTick()

    expect(mounted.host.textContent).toContain('正版直连进服')
    expect(mounted.host.textContent).toContain('尚未启用 Microsoft OIDC 身份提供方')
    expect(mounted.host.textContent).toContain('未就绪')

    findButton(mounted.host, '保存').click()
    findButton(mounted.host, '前往配置提供方').click()
    findButton(mounted.host, '刷新公钥').click()
    await nextTick()

    expect(saved).toBe(1)
    expect(managedProviders).toBe(1)
    expect(refreshedKeys).toBe(1)
    expect(updates).toEqual([])
    mounted.unmount()
  })

  it('shows ready badge and hides Microsoft warning when configured', async () => {
    const mounted = mountCard({
      modelValue: {
        enabled: true,
        require_enabled_provider: true,
      },
      status: {
        enabled: true,
        require_enabled_provider: true,
        updated_at: 200,
        has_enabled_microsoft_provider: true,
        public_keys_ready: true,
      },
      dirty: false,
      saving: false,
      refreshingKeys: false,
    })
    await nextTick()

    expect(mounted.host.textContent).not.toContain('尚未启用 Microsoft OIDC 身份提供方')
    expect(mounted.host.textContent).toContain('已就绪')
    mounted.unmount()
  })
})
