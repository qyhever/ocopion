export interface ProjectItem {
  id: number
  name: string
  type: string
  isEnabled: BooleanEnum
  isSystemDefault: BooleanEnum
  createdAt: string
  createdBy: number
  updatedAt: string
  updatedBy: number
  [key: string]: unknown
}

export interface SearchForm extends IPaginationQuery {
  type: string
  isEnabled: number | null
  isSystemDefault: number | null
  keyword: string
  createTimeRange: string[]
  updateTimeRange: string[]
  effectiveTimeRange: string[]
}

export interface PaginationListRequest extends IPaginationQuery {
  type: string
  isEnabled: string
  isSystemDefault: string
  keyword: string
  createTimeStart: string
  createTimeEnd: string
  updateTimeStart: string
  updateTimeEnd: string
  effectiveTimeStart: string
  effectiveTimeEnd: string
}

export interface CreateProjectRequest {
  name: string
  description: string
  type: string
  isEnabled: BooleanEnum
  effectiveTimeStart: string
  effectiveTimeEnd: string
}

export interface UpdateProjectRequest extends Partial<CreateProjectRequest> {
  id: number
}

export interface SaveProjectForm {
  name: string
  description: string
  type: string
  isEnabled: BooleanEnum
  effectiveTimeRange: string[]
}
