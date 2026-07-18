const DEMO_MODE_KEY = 'demo_mode'
const DEMO_TOKEN_PREFIX = 'demo-token-'

export function isDemoMode(): boolean {
  return localStorage.getItem(DEMO_MODE_KEY) === 'true'
}

export function isDemoToken(token: string | null | undefined): boolean {
  return !!token && token.startsWith(DEMO_TOKEN_PREFIX)
}

export function enableDemoMode(): void {
  localStorage.setItem(DEMO_MODE_KEY, 'true')
}

export function disableDemoMode(): void {
  localStorage.removeItem(DEMO_MODE_KEY)
}

export function createDemoToken(): string {
  return `${DEMO_TOKEN_PREFIX}${crypto.randomUUID()}`
}
