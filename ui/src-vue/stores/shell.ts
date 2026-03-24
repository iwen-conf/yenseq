// @ts-nocheck
import { defineStore } from 'pinia'

import { shellActions } from './modules/actions-shell'
import { shellGetters } from './modules/getters'
import { createShellState } from './modules/state'

export const useShellStore = defineStore('shell', {
  state: createShellState,
  getters: shellGetters,
  actions: shellActions,
})
