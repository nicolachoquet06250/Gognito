// Types de l'API interne /_ui/api/* (données réelles du binaire Go).
export interface Pool {
  id: string; name: string; region: string; users: number; groups: number
  clients: number; mfa: 'OFF' | 'OPTIONAL' | 'ON'; passwordPolicy: string; created: string
}
export interface AppClient {
  id: string; name: string; hasSecret: boolean; flows: string[]; tokenValidity: string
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
export const seedYaml = `pools:
  - id: eu-west-3_ArduinoBlock
    name: arduino-block-studio
    region: eu-west-3
    mfa: OPTIONAL
    clients:
      - id: gognito-arduino-block-web
        name: web
        secret: secret-local-arduino-block
    groups: [super-admin, support, finance]
    users:
      - email: nicolas@exemple.fr
        password: Owner!2026
        groups: [super-admin]
        confirmed: true
        totpSecret: JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP`
