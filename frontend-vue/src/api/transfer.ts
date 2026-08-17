import request from '@/api/request'
import type { TransferResponse, TransferRequestDTO, TransferApprovalDTO, ApiResponse, PageResponse, TransferQueryDTO } from '@/types'
import { useAuthStore } from '@/stores/auth'

export interface TransferQueryParams extends Partial<TransferQueryDTO> {
  keyword?: string
  pageNo?: number
  pageSize?: number
}

/**
 * 鍒涘缓璋冨矖鐢宠
 */
export const createTransfer = (data: TransferRequestDTO) => {
  return request.post<TransferResponse>('/system/transfer', data)
}

/**
 * 浠诲姟4锛氫釜浜轰腑蹇冨彂璧疯皟宀? * - 鑷姩浠?authStore 娉ㄥ叆 userId锛堜粎鑳戒负鑷繁鐢宠锛? * - 鍚庣 TransferServiceImpl 宸叉牎楠?operatorId == req.userId
 */
export const applyTransferForSelf = (payload: { toDeptId: string; toRoleId?: string; reason: string }) => {
  const authStore = useAuthStore()
  const userId = authStore.userInfo?.user_id
  if (!userId) {
    return Promise.reject(new Error('鏈瘑鍒埌褰撳墠鐧诲綍鐢ㄦ埛'))
  }
  return createTransfer({
    userId: String(userId),
    toDeptId: payload.toDeptId,
    toRoleId: payload.toRoleId,
    reason: payload.reason
  })
}

/**
 * 鎾ゅ洖璋冨矖鐢宠
 */
export const cancelTransfer = (transferId: string) => {
  return request.delete(`/system/transfer/${transferId}`)
}

/**
 * 绗竴绾у鎵癸紙鏈儴闂ㄥ鎵癸級
 */
export const approveStep1 = (transferId: string, data: TransferApprovalDTO) => {
  return request.put<TransferResponse>(`/system/transfer/${transferId}/step1`, data)
}

/**
 * 绗簩绾у鎵癸紙瀵规柟閮ㄩ棬瀹℃壒锛? */
export const approveStep2 = (transferId: string, data: TransferApprovalDTO) => {
  return request.put<TransferResponse>(`/system/transfer/${transferId}/step2`, data)
}

/**
 * 绗笁绾у鎵癸紙涓婄骇棰嗗瀹℃壒锛? */
export const approveStep3 = (transferId: string, data: TransferApprovalDTO) => {
  return request.put<TransferResponse>(`/system/transfer/${transferId}/step3`, data)
}

/**
 * 椹冲洖璋冨矖鐢宠
 */
export const rejectTransfer = (transferId: string, data: TransferApprovalDTO) => {
  return request.put<TransferResponse>(`/system/transfer/${transferId}/reject`, data)
}

/**
 * 鑾峰彇璋冨矖鐢宠璇︽儏
 */
export const getTransferById = (transferId: string) => {
  return request.get<TransferResponse>(`/system/transfer/${transferId}`)
}

/**
 * 鍒嗛〉鏌ヨ璋冨矖鐢宠
 */
export const getTransferList = (params?: TransferQueryParams) => {
  return request.get<PageResponse<TransferResponse>>('/system/transfer', { params })
}

/**
 * 鑾峰彇鎴戠殑寰呭鎵瑰垪琛? */
export const getMyPendingApprovals = () => {
  return request.get<TransferResponse[]>('/system/transfer/my/pending')
}

/**
 * 鑾峰彇鎴戠殑鐢宠鍒楄〃
 */
export const getMyApplications = () => {
  return request.get<TransferResponse[]>('/system/transfer/my/applications')
}
