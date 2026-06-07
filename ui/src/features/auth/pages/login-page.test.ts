import { describe, expect, it } from 'vitest'
import { identityLoginVisibility } from './login-page'

describe('identityLoginVisibility', () => {
  it('shows OIDC when OnePassKey is configured but unavailable', () => {
    expect(
      identityLoginVisibility({
        oidc_enabled: true,
        onepasskey_enabled: true,
        onepasskey_available: false,
      }),
    ).toEqual({
      showIdentityLogin: true,
      showOIDC: true,
      showOnePassKey: false,
    })
  })

  it('shows both identity options when both are available', () => {
    expect(
      identityLoginVisibility({
        oidc_enabled: true,
        onepasskey_enabled: true,
        onepasskey_available: true,
      }),
    ).toEqual({
      showIdentityLogin: true,
      showOIDC: true,
      showOnePassKey: true,
    })
  })

  it('keeps identity login hidden when no identity provider is enabled', () => {
    expect(identityLoginVisibility({ oidc_enabled: false })).toEqual({
      showIdentityLogin: false,
      showOIDC: false,
      showOnePassKey: false,
    })
  })
})
