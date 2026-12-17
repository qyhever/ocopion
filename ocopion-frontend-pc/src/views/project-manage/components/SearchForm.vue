<template>
  <div>
    <div class="flex justify-between items-center pb-5">
      <div class="flex">
        <div class="flex gap-4">
          <t-input
            v-model="formModel.keyword"
            placeholder="请输入名称/ID查询"
            clearable
            style="width: 240px"
            @change="onInputChangeDebounced"
            @enter="changeQuery"
          >
            <template #suffixIcon>
              <Search class="w-4 h-4 text-gray-400" />
            </template>
          </t-input>
          <ExpandButton v-model="expand" />
        </div>
      </div>
      <router-link to="/project-manage/add">
        <t-button>新增</t-button>
      </router-link>
    </div>
    <div v-show="expand" class="pb-5 space-y-4">
      <div class="grid 2xl:grid-cols-4 xl:grid-cols-3 lg:grid-cols-2 grid-cols-1 gap-4">
        <div class="col-span-1">
          <div class="flex items-center gap-2">
            <span class="basis-30 text-right">项目类型</span>
            <t-select v-model="formModel.type" clearable>
              <t-option v-for="item in enumProjectType.arr" :key="item.value" :value="item.value" :label="item.label"></t-option>
            </t-select>
          </div>
        </div>
        <div class="col-span-1">
          <div class="flex items-center gap-2">
            <span class="basis-30 text-right">启用</span>
            <t-select v-model="formModel.isEnabled" clearable>
              <t-option v-for="item in enumEnabled.arr" :key="item.value" :value="item.value" :label="item.label"></t-option>
            </t-select>
          </div>
        </div>
        <div class="col-span-1">
          <div class="flex items-center gap-2">
            <span class="basis-30 text-right">系统默认</span>
            <t-select v-model="formModel.isSystemDefault" clearable>
              <t-option v-for="item in enumEnabled.arr" :key="item.value" :value="item.value" :label="item.label"></t-option>
            </t-select>
          </div>
        </div>
        <div class="col-span-1">
          <div class="flex items-center gap-2">
            <span class="basis-30 text-right">创建时间</span>
            <t-date-range-picker
              v-model="formModel.createTimeRange"
              :placeholder="['开始日期', '结束日期']"
              clearable
            />
          </div>
        </div>
        <div class="col-span-1">
          <div class="flex items-center gap-2">
            <span class="basis-30 text-right">更新时间</span>
            <t-date-range-picker
              v-model="formModel.updateTimeRange"
              :placeholder="['开始日期', '结束日期']"
              clearable
            />
          </div>
        </div>
        <div class="col-span-1">
          <div class="flex items-center gap-2">
            <span class="basis-30 text-right">生效时间</span>
            <t-date-range-picker
              v-model="formModel.effectiveTimeRange"
              :placeholder="['开始日期', '结束日期']"
              clearable
            />
          </div>
        </div>
      </div>
      <div class="flex justify-end gap-3">
        <t-button theme="default" @click="onReset">
          重置
        </t-button>
        <t-button theme="primary" @click="changeQuery">
          查询
        </t-button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { Search } from 'lucide-vue-next'
import { useVModel } from '@vueuse/core'
import { debounce } from 'lodash-es'
import ExpandButton from '@/components/ExpandButton.vue'
import { enumProjectType, enumEnabled } from '@/utils/enum'
import type {
  SearchForm as ISearchForm,
  PaginationListRequest
} from '../type'
import { searchFormToRequest } from '../model'

const expand = ref(false)

defineOptions({
  name: 'SearchForm'
})

interface Props {
  queryModel: ISearchForm
}

const props = withDefaults(defineProps<Props>(), {})

const emit = defineEmits<{
  (e: 'change-query', query: PaginationListRequest): void
  (e: 'reset'): void
}>()

const formModel = useVModel(props, 'queryModel')

const onInputChangeDebounced = debounce(() => {
  changeQuery()
}, 300)

const changeQuery = () => {
  emit('change-query', searchFormToRequest(formModel.value))
}

const onReset = () => {
  emit('reset')
}
</script>