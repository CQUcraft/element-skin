import { register, resetPassword, sendVerificationCode, siteLogin, siteLogout } from '../../auth'
import type { ApiCase } from './types'

export function authApiCases(): ApiCase[] {
  return [
    {
      name: 'siteLogin posts credentials to /v2/auth/login',
      method: 'post',
      call: () => siteLogin({ email: 'user@example.com', password: 'Password123' }),
      args: ['/v2/auth/login', { email: 'user@example.com', password: 'Password123' }],
    },
    {
      name: 'register posts account payload to /v2/auth/register',
      method: 'post',
      call: () =>
        register({
          email: 'new@example.com',
          password: 'Password123',
          username: 'NewUser',
          invite: 'INVITE',
          code: 'CODE1234',
        }),
      args: [
        '/v2/auth/register',
        {
          email: 'new@example.com',
          password: 'Password123',
          username: 'NewUser',
          invite: 'INVITE',
          code: 'CODE1234',
        },
      ],
    },
    {
      name: 'sendVerificationCode posts verification request',
      method: 'post',
      call: () => sendVerificationCode({ email: 'user@example.com', type: 'reset' }),
      args: ['/v2/auth/verification-code', { email: 'user@example.com', type: 'reset' }],
    },
    {
      name: 'sendVerificationCode posts invite code when bypassing email policy',
      method: 'post',
      call: () =>
        sendVerificationCode({ email: 'guest@gmail.com', type: 'register', invite: 'INV-1' }),
      args: [
        '/v2/auth/verification-code',
        { email: 'guest@gmail.com', type: 'register', invite: 'INV-1' },
      ],
    },
    {
      name: 'resetPassword posts reset payload',
      method: 'post',
      call: () =>
        resetPassword({ email: 'user@example.com', password: 'NewPassword123', code: 'RESET123' }),
      args: [
        '/v2/auth/password/reset',
        { email: 'user@example.com', password: 'NewPassword123', code: 'RESET123' },
      ],
    },
    {
      name: 'siteLogout posts to /v2/auth/logout',
      method: 'post',
      call: siteLogout,
      args: ['/v2/auth/logout'],
    },
  ]
}
