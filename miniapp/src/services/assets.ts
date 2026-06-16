import { request } from './request'
import { toQuery } from '@/utils/query'

function normalizeList(payload: any) { return Array.isArray(payload) ? { items: payload.map(normalizeAssetListItem) } : { items: (payload?.items || []).map(normalizeAssetListItem), total: payload?.total || payload?.items?.length || 0 } }
export function listAssets(params: any = {}) { return request({ url: '/assets' + toQuery(params) }).then(normalizeList) }
export function getAsset(id: string) { return request({ url: '/assets/' + id }).then(normalizeAssetDetail) }
export function getAssetByCode(code: string) { return request({ url: '/assets/by-code/' + encodeURIComponent(code) }).then(normalizeAssetDetail) }
export function createAssetClaim(data: any) { return request({ url: '/asset-claims', method: 'POST', data }) }
export function createAssetRepair(data: any) { return request({ url: '/asset-repairs', method: 'POST', data }) }
export function createAssetScrap(data: any) { return request({ url: '/asset-scraps', method: 'POST', data }) }

const flowConfigs: Record<string, any> = {
  claim: { type: 'claim', listTitle: '领用记录', detailTitle: '领用详情', createTitle: '资产领用', base: '/asset-claims', bizType: 'AssetClaim' },
  repair: { type: 'repair', listTitle: '维修记录', detailTitle: '维修详情', createTitle: '资产维修', base: '/asset-repairs', bizType: 'AssetRepair' },
  scrap: { type: 'scrap', listTitle: '报废记录', detailTitle: '报废详情', createTitle: '资产报废', base: '/asset-scraps', bizType: 'AssetScrap' },
}

export function assetFlowConfig(type: string) { return flowConfigs[type] || flowConfigs.claim }
export function assetFlowTypes() { return Object.values(flowConfigs) }
export function assetFlowTypeFromBizType(bizType: string) { const found = Object.values(flowConfigs).find((cfg: any) => cfg.bizType === bizType); return (found as any)?.type || 'claim' }
export function listAssetFlows(type: string, params: any = {}) { const cfg = assetFlowConfig(type); return request({ url: cfg.base + toQuery(params) }).then(normalizeList) }
export function getAssetFlow(type: string, id: string) { const cfg = assetFlowConfig(type); return request({ url: cfg.base + '/' + id }) }
export function resubmitAssetFlow(type: string, id: string) { const cfg = assetFlowConfig(type); return request({ url: cfg.base + '/' + id + '/resubmit', method: 'POST' }) }
export function returnAssetClaim(id: string) { return request({ url: '/asset-claims/' + id + '/return', method: 'POST' }) }
export function completeAssetRepair(id: string, data: any) { return request({ url: '/asset-repairs/' + id + '/complete', method: 'POST', data }) }
export function workflowTasksForAssetFlow(type: string, id: string) { const cfg = assetFlowConfig(type); return request({ url: '/workflow/instances/' + cfg.bizType + '/' + id + '/tasks' }) }

function normalizeAssetDetail(payload: any) { return payload || {} }
function normalizeAssetListItem(payload: any) { return payload || {} }
