// @ts-nocheck
import { getErrorMessage } from '../../../src/api'
import { publishLiveSync } from '../../../src/workspace/liveSync'

export function finishPageTask(store, notice, scopes = []) {
  if (scopes.length > 0) {
    publishLiveSync(scopes)
  }
  if (notice) {
    store.pageNotice = notice
  }
}

export async function runPageTask(store, fallbackError, work) {
  store.pageBusy = true
  try {
    return await work()
  } catch (error) {
    store.pageError = getErrorMessage(error, fallbackError)
    return undefined
  } finally {
    store.pageBusy = false
  }
}
