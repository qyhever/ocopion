<template>
  <div class="p-5">
    <div class="bg-white rounded-lg p-4">
      <h2 class="text-lg font-semibold mb-4">项目管理</h2>
      <SearchForm :query-model="queryModel" @reset="handleReset" @change-query="handleSearch" />
      <ViewList
        :data-source="dataSource"
        :loading="loading"
        :current-page="queryModel.pageNum"
        :page-size="queryModel.pageSize"
        :total="total"
        :selected-row-keys="selectedRowKeys"
        @change="handleTableChange"
        @update:selected-row-keys="setSelectedRowKeys"
        @delete="onDelete"
        @toggle-enable="onToggleEnable"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { cloneDeep } from 'lodash-es'
import { MessagePlugin } from 'tdesign-vue-next'
import { useQueryClient } from '@tanstack/vue-query'
import SearchForm from './components/SearchForm.vue'
import ViewList from './components/ViewList.vue'
import { usePagination } from '@/hooks/usePagination'

import {
  defaultSearchForm,
  searchFormToRequest
} from './model'
import { batchDeleteProjects, getProjects, updateProject } from './service'
import type {
  ProjectItem,
  PaginationListRequest,
  SearchForm as ISearchForm
} from './type'

defineOptions({
  name: 'ProjectManageView'
})

const queryModel = ref<ISearchForm>(cloneDeep(defaultSearchForm))

const {
  loading,
  dataSource,
  total,
  queryModel: paginationRequestModel,
  deleteItems,
  selectedRowKeys,
  setSelectedRowKeys,
  handleTableChange,
  handleSearch,
  handleReset,
} = usePagination<ProjectItem, PaginationListRequest>({
  queryKey: 'projects',
  queryFn: getProjects,
  initialQuery: searchFormToRequest(queryModel.value),
  deleteMutation: {
    mutationFn: ({ ids }) => batchDeleteProjects(ids),
  },
})

const onDelete = async (row: ProjectItem) => {
  try {
    await deleteItems?.([row.id])
  } catch {
    // 请求层统一展示错误。
  }
}

const queryClient = useQueryClient()

const onToggleEnable = async (row: ProjectItem) => {
  const queryKey = ['projects', { ...paginationRequestModel.value }]
  const nextEnabled = row.isEnabled === 1 ? 0 : 1

  try {
    const updated = await updateProject({ id: row.id, isEnabled: nextEnabled })

    queryClient.setQueryData<IPaginationResponse<ProjectItem>>(queryKey, (previous) => {
      if (!previous) return previous

      return {
        ...previous,
        list: previous.list.map((item) =>
          item.id === row.id ? { ...item, isEnabled: updated.isEnabled } : item,
        ),
      }
    })

    MessagePlugin.closeAll()
    MessagePlugin.success(nextEnabled === 1 ? '启用成功' : '禁用成功')
  } catch {
    // 请求层统一展示错误。
  }
}

</script>