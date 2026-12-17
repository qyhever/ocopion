<template>
  <div class="p-5">
    <div class="p-5 bg-white rounded-sm space-y-4">
      <div class="flex items-center gap-4">
        <router-link to="/project-manage" replace class="flex">
          <t-link hover="color" theme="primary">
            <div class="flex items-center">
              <ChevronLeft class-name="w-4 h-4" />
              返回
            </div>
          </t-link>
        </router-link>
        <h3 class="text-base font-bold">{{ pageTitle }}</h3>
      </div>
      <t-alert v-if="!isCreate && projectId === undefined" theme="error" message="id：必须是正整数" />
      <t-form v-else ref="formRef" :data="formModel" :rules="rules" label-width="100px" @submit="onSubmit">
        <t-form-item label="项目名称" name="name">
          <t-input v-model="formModel.name" placeholder="请输入项目名称" clearable style="width: 360px" />
        </t-form-item>
        <t-form-item label="项目类型" name="type">
          <t-radio-group v-model="formModel.type">
            <t-radio v-for="item in enumProjectType.arr" :key="item.value" :value="item.value">{{ item.label }}</t-radio>
          </t-radio-group>
        </t-form-item>
        <t-form-item label="是否启用" name="isEnabled">
          <t-radio-group v-model="formModel.isEnabled">
            <t-radio v-for="item in enumEnabled.arr" :key="item.value" :value="item.value">{{ item.label }}</t-radio>
          </t-radio-group>
        </t-form-item>
        <t-form-item label="有效时间" name="effectiveTimeRange">
          <t-date-range-picker
            v-model="formModel.effectiveTimeRange"
            :placeholder="['开始日期', '结束日期']"
            clearable
            style="width: 360px"
          />
        </t-form-item>
        <t-form-item label="项目描述" name="description">
          <t-textarea v-model="formModel.description" placeholder="请输入项目描述" style="width: 300px" />
        </t-form-item>
        <t-form-item>
          <t-space size="small">
            <t-button theme="default" variant="base" @click="onReset">重置</t-button>
            <t-button theme="primary" type="submit" :loading="creating || updating">提交</t-button>
          </t-space>
        </t-form-item>
      </t-form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, onBeforeMount, watch } from 'vue'
import { useRouter } from 'vue-router'
import { cloneDeep } from 'lodash-es'
import type { FormProps, FormInstanceFunctions } from 'tdesign-vue-next'
import { MessagePlugin } from 'tdesign-vue-next'
import { ChevronLeft } from 'lucide-vue-next'
import { skipToken, useQuery, useMutation, useQueryClient } from '@tanstack/vue-query'
import type { CreateProjectRequest, UpdateProjectRequest, SaveProjectForm } from './type'
import { createProject, updateProject, getProjectDetail } from './service'
import { enumProjectType, enumEnabled } from '@/utils/enum'
import { useAppStore } from '@/stores/app'

defineOptions({
  name: 'ProjectAddOrEditView',
})

const { isCreate, projectId } = defineProps<{
  isCreate?: boolean
  projectId?: number
}>()

const defaultFormModel: SaveProjectForm = {
  name: '',
  description: '',
  type: '1',
  isEnabled: 1,
  effectiveTimeRange: [],
}

const { mutateAsync: runCreateProject, isPending: creating } = useMutation({
  mutationFn: (data: CreateProjectRequest) => createProject(data),
})

const { mutateAsync: runUpdateProject, isPending: updating } = useMutation({
  mutationFn: (data: UpdateProjectRequest) => updateProject(data),
  onSuccess: () => {},
  onError: () => {},
})

const appStore = useAppStore()
const router = useRouter()
const queryClient = useQueryClient()
const formModel = ref(cloneDeep(defaultFormModel))
const rules = ref({
  name: [{ required: true, message: '请输入项目名称' }],
  type: [{ required: true, message: '请选择项目类型' }],
  isEnabled: [{ required: true, message: '请选择是否启用' }],
  effectiveTimeRange: [{ required: true, message: '请选择有效时间' }],
})
const formRef = ref<FormInstanceFunctions>()

const pageTitle = computed(() => {
  return isCreate ? '新增项目' : '编辑项目'
})

const { data: projectDetail } = useQuery({
  queryKey: ['project-detail', () => projectId],
  queryFn: computed(() => {
    const id = projectId
    return id === undefined ? skipToken : () => getProjectDetail(id)
  }),
})

const dateFormatter = new Intl.DateTimeFormat('sv-SE', {
  timeZone: 'Asia/Shanghai',
  year: 'numeric',
  month: '2-digit',
  day: '2-digit',
})

watch(
  projectDetail,
  (detail) => {
    if (isCreate || !detail) return

    const { effectiveTimeStart, effectiveTimeEnd } = detail

    formModel.value = {
      name: detail.name,
      description: typeof detail.description === 'string' ? detail.description : '',
      type: detail.type,
      isEnabled: detail.isEnabled,
      effectiveTimeRange:
        typeof effectiveTimeStart === 'string' && typeof effectiveTimeEnd === 'string'
          ? [effectiveTimeStart, effectiveTimeEnd].map((time) =>
              dateFormatter.format(new Date(time)),
            )
          : [],
    }
  },
  { immediate: true },
)

const onReset = () => {
  formModel.value = cloneDeep(defaultFormModel)
  formRef.value?.clearValidate()
}

const normalizeParams = (params: SaveProjectForm) => {
  const obj = {
    name: params.name,
    description: params.description,
    type: params.type,
    isEnabled: params.isEnabled,
    effectiveTimeStart: params.effectiveTimeRange[0] ? params.effectiveTimeRange[0] + 'T00:00:00+08:00' : '',
    effectiveTimeEnd: params.effectiveTimeRange[1] ? params.effectiveTimeRange[1] + 'T23:59:59+08:00' : '',
  }
  return obj
}

const onSubmit: FormProps['onSubmit'] = async ({ validateResult, firstError }) => {
  try {
    if (validateResult !== true) {
      console.log('Validate Errors: ', firstError, validateResult)
      return
    }
    if (isCreate) {
      const params = normalizeParams(formModel.value)
      await runCreateProject(params)
    } else {
      if (projectId === undefined) return
      const params = {
        ...normalizeParams(formModel.value),
        id: projectId,
      }
      await runUpdateProject(params)
    }
    const projectListQuery = { queryKey: ['projects'] }
    await queryClient.cancelQueries(projectListQuery)
    await queryClient.invalidateQueries(projectListQuery)
    MessagePlugin.closeAll()
    MessagePlugin.success(isCreate ? '新增成功' : '编辑成功')
    appStore.deleteTabNav(projectId ? router.currentRoute.value.path + '__' + projectId : router.currentRoute.value.path)
    router.replace({ path: '/project-manage' })
  } catch (error) {
    console.log('error: ', error)
  }
}

onBeforeMount(async () => {})
</script>

<style scoped></style>
