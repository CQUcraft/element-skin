<template>
  <UiCard class="mb-6" shadow="never">
    <template #header>
      <div class="flex justify-between items-center gap-3">
        <div class="flex items-center gap-2 font-semibold text-[var(--color-heading)]">
          <el-icon><Link /></el-icon>
          <span>正版直连进服</span>
          <DirtyTag :visible="dirty" />
        </div>
        <el-button
          type="primary"
          size="small"
          @click="$emit('save')"
          :loading="saving"
          class="hover-lift"
        >
          保存
        </el-button>
      </div>
    </template>

    <el-form label-position="top">
      <el-form-item label="允许已绑定正版账号使用官方登录进服">
        <div class="flex flex-col gap-2 w-full">
          <el-switch
            :model-value="modelValue.enabled"
            @update:model-value="updateField('enabled', Boolean($event))"
          />
          <p class="m-0 text-xs text-[var(--color-text-light)] leading-normal">
            独立对接 Mojang 官方验证与公钥，无需在 Fallback
            服务中配置 Mojang 上游。玩家必须先在皮肤站完成 Microsoft
            身份与正版角色绑定，且账号未被封禁，方可使用官方正版客户端进入服务器。
          </p>
        </div>
      </el-form-item>

      <el-form-item v-if="modelValue.enabled" label="Microsoft 身份提供方停用时阻断正版进服">
        <div class="flex flex-col gap-2 w-full">
          <el-switch
            :model-value="modelValue.require_enabled_provider"
            @update:model-value="updateField('require_enabled_provider', Boolean($event))"
          />
          <p class="m-0 text-xs text-[var(--color-text-light)] leading-normal">
            关闭时，停用 Microsoft 提供方仅禁止新增绑定，已绑定老玩家仍可正版进服；开启后将一并阻断。
          </p>
        </div>
      </el-form-item>
    </el-form>

    <div class="flex flex-col gap-3 mt-2">
      <el-alert
        v-if="status && !status.has_enabled_microsoft_provider"
        type="warning"
        :closable="false"
        show-icon
        title="尚未启用 Microsoft OIDC 身份提供方"
      >
        <div class="flex flex-wrap items-center justify-between gap-2 text-xs">
          <span>玩家需要先通过 Microsoft 身份提供方完成绑定，才能使用官方登录进服。</span>
          <el-button link type="primary" size="small" @click="$emit('manage-providers')">
            前往配置提供方
          </el-button>
        </div>
      </el-alert>

      <div
        v-if="status && (status.enabled || modelValue.enabled)"
        class="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-[var(--color-border)] bg-[var(--color-background-soft)] px-4 py-3"
      >
        <div class="flex items-center gap-2 text-sm text-[var(--color-heading)]">
          <span>Mojang 官方公钥状态</span>
          <el-tag :type="status.public_keys_ready ? 'success' : 'warning'" size="small">
            {{ status.public_keys_ready ? '已就绪' : '未就绪' }}
          </el-tag>
        </div>
        <el-button
          size="small"
          plain
          :icon="Refresh"
          :loading="refreshingKeys"
          @click="$emit('refresh-keys')"
        >
          刷新公钥
        </el-button>
      </div>
    </div>
  </UiCard>
</template>

<script setup lang="ts">
import { Link, Refresh } from '@element-plus/icons-vue'
import UiCard from '@/components/ui/UiCard.vue'
import DirtyTag from '@/components/common/DirtyTag.vue'
import type { OfficialJoinPolicyInput, OfficialJoinPolicyStatus } from '@/api/types'

const props = defineProps<{
  modelValue: OfficialJoinPolicyInput
  status: OfficialJoinPolicyStatus | null
  dirty: boolean
  saving: boolean
  refreshingKeys: boolean
}>()

const emit = defineEmits<{
  'update:modelValue': [value: OfficialJoinPolicyInput]
  save: []
  'refresh-keys': []
  'manage-providers': []
}>()

function updateField<K extends keyof OfficialJoinPolicyInput>(
  key: K,
  value: OfficialJoinPolicyInput[K],
) {
  emit('update:modelValue', {
    ...props.modelValue,
    [key]: value,
  })
}
</script>
