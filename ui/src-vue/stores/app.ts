// @ts-nocheck
import { storeToRefs } from 'pinia'
import { proxyRefs } from 'vue'

import { bindStoreActions, createFacadeDerived, splitFeedbackRefs } from './modules/selectors'
import { useDocumentsStore } from './documents'
import { useShellStore } from './shell'
import { useWorkspaceStore } from './workspace'

let facadeInstance = null

function createFacade(shell, documents, workspace) {
  const shellRefs = storeToRefs(shell)
  const documentRefs = storeToRefs(documents)
  const workspaceRefs = storeToRefs(workspace)

  const { rest: restShellRefs } = splitFeedbackRefs(shellRefs)
  const { rest: restDocumentRefs } = splitFeedbackRefs(documentRefs)
  const { rest: restWorkspaceRefs } = splitFeedbackRefs(workspaceRefs)
  const derived = createFacadeDerived(shellRefs, documentRefs, workspaceRefs)

  return proxyRefs({
    ...restShellRefs,
    ...restDocumentRefs,
    ...restWorkspaceRefs,
    ...derived,
    ...bindStoreActions(shell),
    ...bindStoreActions(documents),
    ...bindStoreActions(workspace),
    clearFeedback(kind = 'all') {
      if (kind === 'all' || kind === 'notice') {
        shell.pageNotice = ''
        documents.pageNotice = ''
        workspace.pageNotice = ''
      }
      if (kind === 'all' || kind === 'error') {
        shell.pageError = ''
        documents.pageError = ''
        workspace.pageError = ''
      }
    },
  })
}

export function useAppStore() {
  const shell = useShellStore()
  const documents = useDocumentsStore()
  const workspace = useWorkspaceStore()

  if (!facadeInstance) {
    facadeInstance = createFacade(shell, documents, workspace)
  }

  return facadeInstance
}
