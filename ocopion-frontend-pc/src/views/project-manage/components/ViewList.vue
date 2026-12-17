<template>
  <t-table
    row-key="id"
    :data="dataSource"
    :columns="columns"
    :loading="loading"
    :pagination="pagination"
    :selected-row-keys="selectedRowKeys"
    table-layout="fixed"
    @change="emit('change', $event)"
    @select-change="onSelectChange"
  >
    <template #type="{ row }">
      {{ enumProjectType.obj[row.type as keyof typeof enumProjectType.obj] }}
    </template>
    <template #isEnabled="{ row }">
      <span :class="row.isEnabled === 1 ? 'text-blue-400' : 'text-red-400'">
        {{ row.isEnabled === 1 ? '已启用' : '已禁用' }}
      </span>
    </template>
    <template #isSystemDefault="{ row }">
      <span :class="row.isSystemDefault === 1 ? 'text-blue-400' : 'text-red-400'">
        {{ row.isSystemDefault === 1 ? '是' : '否' }}
      </span>
    </template>
    <template #effectiveTimeStart="{ row }">
      {{ formatDateTime(row.effectiveTimeStart) }}
    </template>
    <template #effectiveTimeEnd="{ row }">
      {{ formatDateTime(row.effectiveTimeEnd) }}
    </template>
    <template #createdAt="{ row }">
      {{ formatDateTime(row.createdAt) }}
    </template>
    <template #updatedAt="{ row }">
      {{ formatDateTime(row.updatedAt) }}
    </template>

    <template #operation="{ row }">
      <div class="flex gap-x-3">
        <router-link :to="`/project-manage/edit?id=${row.id}&label=${row.name}`">
          <t-link theme="primary" hover="color">编辑</t-link>
        </router-link>
        <t-link theme="danger" hover="color" @click="emit('delete', row)">删除</t-link>
        <t-link
          :theme="row.isEnabled ? 'danger' : 'primary'"
          hover="color"
          @click="emit('toggle-enable', row)"
        >
          {{ row.isEnabled ? '禁用' : '启用' }}
        </t-link>
      </div>
    </template>
  </t-table>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { TableChangeData } from 'tdesign-vue-next'
import { columns } from '../model'
import type { ProjectItem } from '../type'
import { enumProjectType } from '@/utils/enum'
import { formatDateTime } from '@/utils/date'

defineOptions({ name: 'ViewList' })

const props = defineProps<{
  dataSource: ProjectItem[]
  loading: boolean
  currentPage: number
  pageSize: number
  total: number
  selectedRowKeys: number[]
}>()

const emit = defineEmits<{
  (e: 'change', data: TableChangeData): void
  (e: 'update:selected-row-keys', keys: number[]): void
  (e: 'delete', row: ProjectItem): void
  (e: 'toggle-enable', row: ProjectItem): void
}>()

const pagination = computed(() => ({
  current: props.currentPage,
  pageSize: props.pageSize,
  total: props.total,
  showJumper: true,
  showPageSize: true,
  pageSizeOptions: [10, 20, 50, 100],
}))

const onSelectChange = (keys: Array<string | number>) => {
  emit('update:selected-row-keys', keys.map(Number).filter(Number.isFinite))
}
</script>
