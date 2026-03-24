// @ts-nocheck
import { defineStore } from 'pinia'

import { documentActions } from './modules/actions-documents'
import { createDocumentsState } from './modules/state'

export const useDocumentsStore = defineStore('documents', {
  state: createDocumentsState,
  actions: documentActions,
})
