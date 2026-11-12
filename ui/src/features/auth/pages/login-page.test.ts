import { describe, expect, it } from 'vitest'
import { identityLoginVisibility } from './login-page'

describe('identityLoginVisibility', () => {
  it('shows OIDC when enabled', () => {
    expect(identityLoginVisibility({ oidc_enabled: true })).toEqual({
      showIdentityLogin: true,
      showOIDC: true,
    })
  })

  it('keeps identity login hidden when no identity provider is enabled', () => {
    expect(identityLoginVisibility({ oidc_enabled: false })).toEqual({
      showIdentityLogin: false,
      showOIDC: false,
    })
  })
})
