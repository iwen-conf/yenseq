// @ts-nocheck
import { defineStore } from 'pinia'

import { workspaceActions } from './modules/actions-workspace'
import { workspaceGetters } from './modules/getters'
import { createWorkspaceState } from './modules/state'

export const useWorkspaceStore = defineStore('workspace', {
  state: createWorkspaceState,
  getters: workspaceGetters,
  actions: workspaceActions,
})
