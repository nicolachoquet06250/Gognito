// Types de l'API interne /_ui/api/* (données réelles du binaire Go).
export interface PasswordPolicy {
  MinimumLength: number
  RequireUppercase: boolean
  RequireLowercase: boolean
  RequireNumbers: boolean
  RequireSymbols: boolean
}
export interface Pool {
  id: string; name: string; region: string; users: number; groups: number
  clients: number; mfa: 'OFF' | 'OPTIONAL' | 'ON'; passwordPolicy: string
  policy?: PasswordPolicy; created: string
}
export interface AppClient {
  id: string; name: string; hasSecret: boolean; flows: string[]
  rawFlows?: string[]; accessTtlMin?: number; refreshTtlDays?: number
  tokenValidity: string
}
export interface User {
  sub: string; name: string; email: string; username: string
  status: string; rawStatus: string; groups: string[]; mfa: boolean
  created: string; lastLogin: string; attributes: Record<string, string>
}
export interface Group { name: string; description: string; precedence: number; members: number }
export interface LocalCode {
  id: number; kind: string; email: string; code: string; expires: string; used: boolean
}
export interface VueEnsemble {
  version: string; endpoint: string; pools: number; utilisateurs: number
  groupes: number; codesEnAttente: number
  activite: { quand: string; message: string }[]
  devCodes: boolean; codeDelivery: string; db: string; seed: string
}
