import { request } from './request'

export function getOverview() { return request({ url: '/dashboard/overview' }) }
export function getAlerts(limit = 5) { return request({ url: '/dashboard/alerts?limit=' + limit }) }
export function getMeScope() { return request({ url: '/me/scope' }) }
