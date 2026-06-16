import Taro from '@tarojs/taro'
import { buildURL, request } from './request'
import * as storage from '@/utils/storage'
import { getActiveRole } from '@/utils/session-role'

export function uploadAttachment(filePath: string, name = 'attachment') {
  const tokens = storage.getTokens()
  return new Promise((resolve, reject) => {
    Taro.uploadFile({
      url: buildURL('/settlements/attachments'),
      filePath,
      name: 'file',
      formData: { name },
      header: {
        Authorization: tokens.accessToken ? 'Bearer ' + tokens.accessToken : '',
        'X-CloudPSI-Role': getActiveRole() || '',
      },
      success: (res) => {
        try {
          const body = typeof res.data === 'string' ? JSON.parse(res.data) : res.data
          if (res.statusCode < 200 || res.statusCode >= 300 || body?.error) {
            reject(new Error(body?.error?.message || body?.message || '上传失败'))
            return
          }
          resolve(body?.data || body)
        } catch (err) { reject(err) }
      },
      fail: reject,
    })
  })
}

export function getAttachment(fileName: string) { return request({ url: '/settlements/attachments/' + fileName }) }
