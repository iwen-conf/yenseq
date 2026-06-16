import { request } from './request'

export function createConversation(data: any = {}) { return request({ url: '/conversations', method: 'POST', data }) }
export function sendMessage(conversationId: string, content: string) { return request({ url: '/conversations/' + conversationId + '/messages', method: 'POST', data: { content } }) }
export function commitConversation(conversationId: string) { return request({ url: '/conversations/' + conversationId + '/commit', method: 'POST' }) }
export function cancelConversation(conversationId: string) { return request({ url: '/conversations/' + conversationId + '/cancel', method: 'POST' }) }
