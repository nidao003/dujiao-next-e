import { api, userApi } from './client'
import type { AffiliateWithdrawApplyPayload } from './types'

export const affiliateAPI = {
    trackClick: (data: { affiliate_code: string; visitor_key?: string; landing_path?: string; referrer?: string }) =>
        api.post('/public/affiliate/click', data),
    open: () => userApi.post('/affiliate/open'),
    dashboard: () => userApi.get('/affiliate/dashboard'),
    productRates: (productId: number) => userApi.get(`/affiliate/products/${productId}/rates`),
    commissions: (params?: any) => userApi.get('/affiliate/commissions', { params }),
    withdraws: (params?: any) => userApi.get('/affiliate/withdraws', { params }),
    applyWithdraw: (data: AffiliateWithdrawApplyPayload) =>
        userApi.post('/affiliate/withdraws', data),
    agentDashboard: () => userApi.get('/affiliate/agent/dashboard'),
    agentLinks: (params?: any) => userApi.get('/affiliate/agent/links', { params }),
    createAgentLink: (data: { name: string; code?: string }) => userApi.post('/affiliate/agent/links', data),
    updateAgentLink: (id: number, data: { name: string; code?: string }) =>
        userApi.patch(`/affiliate/agent/links/${id}`, data),
    deleteAgentLink: (id: number) => userApi.delete(`/affiliate/agent/links/${id}`),
    setAgentLinkStatus: (id: number, data: { status: string }) =>
        userApi.patch(`/affiliate/agent/links/${id}/status`, data),
    agentOrders: (params?: any) => userApi.get('/affiliate/agent/orders', { params }),
    bindInvite: (data: { affiliate_code?: string; affiliate_visitor_key?: string }) =>
        userApi.post('/affiliate/invite/bind', data),
    agentSubAgents: (params?: any) => userApi.get('/affiliate/agent/sub-agents', { params }),
}
