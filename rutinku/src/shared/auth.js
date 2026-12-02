const PORTAL_CONFIG = {
  user: {
    tokenKey: "user_token",
    profileKey: "user_profile",
    loginRouteName: "user-login",
    homeRouteName: "user-home",
  },
  admin: {
    tokenKey: "admin_token",
    profileKey: "admin_profile",
    loginRouteName: "admin-login",
    homeRouteName: "admin-dashboard",
  },
}

const getPortalConfig = (portal) => {
  const config = PORTAL_CONFIG[portal]
  if (!config) {
    throw new Error(`Unknown auth portal: ${portal}`)
  }
  return config
}

export class AuthRedirectError extends Error {
  constructor(message) {
    super(message)
    this.name = "AuthRedirectError"
  }
}

export const isAuthRedirectError = (error) => error instanceof AuthRedirectError

export const getToken = (portal) => {
  const config = getPortalConfig(portal)
  return localStorage.getItem(config.tokenKey)
}

export const hasToken = (portal) => Boolean(getToken(portal))

export const setToken = (portal, token) => {
  const config = getPortalConfig(portal)
  localStorage.setItem(config.tokenKey, token)
}

export const getProfile = (portal) => {
  const config = getPortalConfig(portal)
  const raw = localStorage.getItem(config.profileKey)
  if (!raw) return null
  try {
    return JSON.parse(raw)
  } catch {
    return null
  }
}

export const setProfile = (portal, profile) => {
  const config = getPortalConfig(portal)
  if (!profile) {
    localStorage.removeItem(config.profileKey)
    return
  }
  localStorage.setItem(config.profileKey, JSON.stringify(profile))
}

export const clearSession = (portal) => {
  const config = getPortalConfig(portal)
  localStorage.removeItem(config.tokenKey)
  localStorage.removeItem(config.profileKey)
}

export const setSession = (portal, token, profile = null) => {
  setToken(portal, token)
  if (profile) {
    setProfile(portal, profile)
  }
}

export const getLoginRouteName = (portal) => getPortalConfig(portal).loginRouteName

export const getHomeRouteName = (portal) => getPortalConfig(portal).homeRouteName

export const authFetch = async ({ portal, apiBase, router, path, init = {} }) => {
  const token = getToken(portal)
  if (!token) {
    await router.push({ name: getLoginRouteName(portal) })
    throw new AuthRedirectError("missing_auth_token")
  }

  const headers = {
    ...(init.headers || {}),
    Authorization: `Bearer ${token}`,
  }

  const response = await fetch(`${apiBase}${path}`, {
    ...init,
    headers,
  })

  if (response.status === 401) {
    clearSession(portal)
    await router.push({ name: getLoginRouteName(portal) })
    throw new AuthRedirectError("session_expired")
  }

  return response
}

export const logoutAndRedirect = async ({ portal, apiBase, router }) => {
  const token = getToken(portal)
  try {
    await fetch(`${apiBase}/api/logout`, {
      method: "POST",
      headers: token ? { Authorization: `Bearer ${token}` } : {},
    })
  } catch {
    // ignore network errors during logout
  }

  clearSession(portal)
  await router.push({ name: getLoginRouteName(portal) })
}
