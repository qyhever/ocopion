import { get, post, put } from '@/utils/request'
import type { CreateProjectRequest, ProjectItem, PaginationListRequest, UpdateProjectRequest } from './type'

export const getProjects = (params: PaginationListRequest, signal?: AbortSignal) =>
  get<IPaginationResponse<ProjectItem>>('/project', params, { signal })

export const getProjectDetail = (id: number) => get<ProjectItem>(`/project/${id}`)

export const createProject = (data: CreateProjectRequest) => post<ProjectItem>('/project', data)

export const updateProject = (data: UpdateProjectRequest) =>
  put<ProjectItem>(`/project/${data.id}`, data)

export const batchDeleteProjects = (ids: number[]) =>
  post<void>('/project/delete', { ids })
