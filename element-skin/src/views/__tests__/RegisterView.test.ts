import { createApp, nextTick } from 'vue'
import ElementPlus, { ElMessage } from 'element-plus'
import { createMemoryHistory, createRouter } from 'vue-router'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import RegisterView from '../RegisterView.vue'

const authMocks = vi.hoisted(() => ({
  register: vi.fn(),
  sendVerificationCode: vi.fn(),
}))

const publicMocks = vi.hoisted(() => ({
  getPublicSettings: vi.fn(),
}))

vi.mock('@/api/auth', () => authMocks)
vi.mock('@/api/public', () => publicMocks)

beforeEach(() => {
  vi.clearAllMocks()
  publicMocks.getPublicSettings.mockResolvedValue({
    data: {
      allow_register: true,
      require_invite: false,
      email_verify_enabled: false,
      email_suffix_policy: { mode: 'disabled', suffixes: [] },
    },
  })
})

describe('RegisterView API validation errors', () => {
  it('shows the backend password reasons without a public password setting', async () => {
    authMocks.register.mockRejectedValue({
      response: {
        status: 400,
        data: {
          error: {
            object: 'password',
            operation: 'validate',
            reason: 'invalid',
            params: { rules: ['min_length', 'composition'] },
          },
        },
      },
    })
    const mounted = await mountRegisterView()

    try {
      Object.assign(mounted.setup.form, {
        username: 'ValidUser',
        email: 'valid@example.com',
        password: '1234',
        confirmPassword: '1234',
      })

      await mounted.setup.register()
      await flushUI()

      expect(authMocks.register).toHaveBeenCalledTimes(1)
      expect(authMocks.register).toHaveBeenCalledWith({
        username: 'ValidUser',
        email: 'valid@example.com',
        password: '1234',
        code: '',
      })
      expect(document.body.textContent).toContain(
        '注册失败: 密码至少需要8个字符；密码需包含小写字母、大写字母、数字、标点或符号中的至少三类',
      )
    } finally {
      mounted.unmount()
    }
  })

  it('allows non-allowlist email registration and verification when bypass_with_invite is enabled', async () => {
    publicMocks.getPublicSettings.mockResolvedValue({
      data: {
        allow_register: true,
        require_invite: false,
        email_verify_enabled: true,
        email_suffix_policy: {
          mode: 'allowlist',
          suffixes: ['@cqu.edu.cn'],
          bypass_with_invite: true,
        },
      },
    })
    authMocks.sendVerificationCode.mockResolvedValue({ data: { ttl: 300 } })
    authMocks.register.mockResolvedValue({ data: { id: 'user-1' } })

    const mounted = await mountRegisterView()
    try {
      mounted.setup.form.invite = 'INV-BYPASS'
      await flushUI()
      Object.assign(mounted.setup.form, {
        username: 'GuestUser',
        email: 'guest@gmail.com',
        code: '12345678',
        password: 'Password123!',
        confirmPassword: 'Password123!',
      })
      await flushUI()

      await mounted.setup.sendCode()
      expect(authMocks.sendVerificationCode).toHaveBeenCalledTimes(1)
      expect(authMocks.sendVerificationCode).toHaveBeenCalledWith({
        email: 'guest@gmail.com',
        type: 'register',
        invite: 'INV-BYPASS',
      })

      await mounted.setup.register()
      expect(authMocks.register).toHaveBeenCalledTimes(1)
      expect(authMocks.register).toHaveBeenCalledWith({
        username: 'GuestUser',
        email: 'guest@gmail.com',
        password: 'Password123!',
        code: '12345678',
        invite: 'INV-BYPASS',
      })
    } finally {
      mounted.unmount()
    }
  })
})

interface RegisterSetupState {
  form: {
    username: string
    email: string
    password: string
    confirmPassword: string
    invite: string
    code: string
  }
  sendCode: () => Promise<void>
  register: () => Promise<void>
}

async function mountRegisterView() {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/register', component: RegisterView },
      { path: '/login', component: { template: '<div>login</div>' } },
    ],
  })
  await router.push('/register')

  const host = document.createElement('div')
  document.body.appendChild(host)
  const app = createApp(RegisterView)
  app.use(router)
  app.use(ElementPlus)
  app.mount(host)
  await flushUI()

  return {
    setup: app._instance?.setupState as unknown as RegisterSetupState,
    unmount() {
      ElMessage.closeAll()
      app.unmount()
      host.remove()
    },
  }
}

async function flushUI() {
  await Promise.resolve()
  await new Promise((resolve) => setTimeout(resolve, 0))
  await nextTick()
}
