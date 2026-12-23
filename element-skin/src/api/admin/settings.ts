import client from '../client'

import type {
  EmailSuffixPolicy,
  OfficialJoinPolicyInput,
  OfficialJoinPolicyStatus,
} from '../types'

export function getAdminSettingsGroup(group: string): Promise<{ data: Record<string, unknown> }> {
  return client.get(`/v2/admin/settings/${group}`)
}

export function getAdminEmailSuffixPolicy(): Promise<{ data: EmailSuffixPolicy }> {
  return client.get('/v2/admin/settings/email-suffix-policy')
}

export function putAdminEmailSuffixPolicy(policy: EmailSuffixPolicy): Promise<{ data: void }> {
  return client.put('/v2/admin/settings/email-suffix-policy', policy)
}

export function getAdminOfficialJoinPolicy(): Promise<{ data: OfficialJoinPolicyStatus }> {
  return client.get('/v2/admin/settings/official-join')
}

export function putAdminOfficialJoinPolicy(
  policy: OfficialJoinPolicyInput,
): Promise<{ data: OfficialJoinPolicyStatus }> {
  return client.put('/v2/admin/settings/official-join', policy)
}

export function refreshAdminOfficialJoinPublicKeys(): Promise<{ data: OfficialJoinPolicyStatus }> {
  return client.post('/v2/admin/settings/official-join/refresh-keys')
}

export function saveAdminSettingsGroup(
  group: string,
  data: Record<string, unknown>,
): Promise<{ data: void }> {
  return client.post(`/v2/admin/settings/${group}`, data)
}
