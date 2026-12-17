import { ref } from 'vue'
import type { TableProps } from 'tdesign-vue-next'
import type {
  ProjectItem,
  SearchForm,
  PaginationListRequest
} from './type'

export const defaultSearchForm: SearchForm = {
  pageNum: 1,
  pageSize: 10,
  sortField: '',
  sortValue: '',
  type: '',
  isEnabled: null,
  isSystemDefault: null,
  keyword: '',
  createTimeRange: [],
  updateTimeRange: [],
  effectiveTimeRange: [],
}

export const searchFormToRequest = (form: SearchForm): PaginationListRequest => ({
  pageNum: form.pageNum,
  pageSize: form.pageSize,
  sortField: form.sortField,
  sortValue: form.sortValue,
  keyword: form.keyword,
  type: form.type,
  isEnabled: form.isEnabled?.toString() ?? '',
  isSystemDefault: form.isSystemDefault?.toString() ?? '',
  createTimeStart: form.createTimeRange[0] ?? '',
  createTimeEnd: form.createTimeRange[1] ?? '',
  updateTimeStart: form.updateTimeRange[0] ?? '',
  updateTimeEnd: form.updateTimeRange[1] ?? '',
  effectiveTimeStart: form.effectiveTimeRange[0] ?? '',
  effectiveTimeEnd: form.effectiveTimeRange[1] ?? '',
})

export const columns = ref<TableProps<ProjectItem>['columns']>([
  {
    colKey: 'row-select',
    type: 'multiple',
    width: '50',
  },
  {
    colKey: 'id',
    title: 'ID',
    width: '200',
    ellipsis: {
      theme: 'light',
      placement: 'top',
    },
  },
  {
    colKey: 'name',
    title: '项目名称',
    width: '180',
  },
  {
    colKey: 'type',
    title: '项目类型',
    width: '100',
  },
  {
    colKey: 'isEnabled',
    title: '启用/禁用',
    width: '100',
  },
  {
    colKey: 'isSystemDefault',
    title: '系统默认',
    width: '100',
  },
  {
    colKey: 'description',
    title: '描述',
    width: '180',
    ellipsis: {
      theme: 'light',
      placement: 'top',
    },
  },
  {
    colKey: 'effectiveTimeStart',
    title: '生效开始时间',
    width: '180',
  },
  {
    colKey: 'effectiveTimeEnd',
    title: '生效结束时间',
    width: '180',
  },
  {
    colKey: 'createdBy',
    title: '创建人',
    width: '120',
  },
  {
    colKey: 'createdAt',
    title: '创建时间',
    sortType: 'all',
    sorter: true,
    width: '180',
  },
  {
    colKey: 'updatedBy',
    title: '更新人',
    width: '120',
  },
  {
    colKey: 'updatedAt',
    title: '更新时间',
    sortType: 'all',
    sorter: true,
    width: '180',
  },
  {
    colKey: 'operation',
    title: '操作',
    width: '140',
    fixed: 'right',
  },
])
